package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
	"github.com/go-redis/redis/v8"
	"github.com/sirupsen/logrus"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// VehicleSpeedMessage estructura del mensaje de velocidad
type VehicleSpeedMessage struct {
	VehicleID string `json:"vehicle_id" bson:"vehicle_id"`
	Timestamp string `json:"timestamp" bson:"timestamp"`
	Speed     int    `json:"speed" bson:"speed"`
}

// AlertMessage estructura para alertas
type AlertMessage struct {
	VehicleID   string    `json:"vehicle_id"`
	AlertType   string    `json:"alert_type"` // "speed_exceeded" o "critical_speed"
	Speed       int       `json:"speed"`
	Limit       int       `json:"limit"`
	Timestamp   string    `json:"timestamp"`
	Message     string    `json:"message"`
	ProcessedAt time.Time `json:"processed_at"`
}

// VehicleState para tracking de alertas consecutivas
type VehicleState struct {
	ConsecutiveExceeded int
	LastExceeded        time.Time
}

var (
	vehicleStates = make(map[string]*VehicleState)
	speedLimit    = 60
	mqttClient    mqtt.Client
)

func main() {
	log := logrus.New()
	log.Info("Vehicle Worker iniciado")

	// Redis
	redisClient := redis.NewClient(&redis.Options{
		Addr: getenv("REDIS_URL", "redis:6379"),
	})
	defer redisClient.Close()

	// MongoDB
	mongoClient, err := mongo.Connect(context.Background(),
		options.Client().ApplyURI(getenv("MONGODB_URL", "mongodb://vehicle_admin:vehicle_password@mongodb:27017/vehicle_data?authSource=admin")))
	if err != nil {
		log.Fatal("Error MongoDB:", err)
	}
	defer mongoClient.Disconnect(context.Background())

	// Verificar conexión MongoDB
	ctx := context.Background()
	if err := mongoClient.Ping(ctx, nil); err != nil {
		log.Fatal("Error conectando a MongoDB:", err)
	}

	// Configurar MQTT para publicar alertas
	setupMQTTClient(log)

	// Colección para datos de velocidad
	collection := mongoClient.Database("vehicle_data").Collection("vehicle_speeds")

	log.Info("Worker listo para procesar mensajes de velocidad")

	// Bucle principal
	for {
		// Tomar mensaje de Redis
		result, err := redisClient.BRPop(ctx, 5*time.Second, "vehicle_speed_messages").Result()
		if err != nil {
			continue
		}

		if len(result) < 2 {
			continue
		}

		message := result[1]
		log.Infof("Procesando mensaje: %s", message)

		// Parsear el mensaje JSON
		var speedMsg VehicleSpeedMessage
		if err := json.Unmarshal([]byte(message), &speedMsg); err != nil {
			log.Errorf("Error parseando JSON: %v", err)
			continue
		}

		// Validar mensaje
		if speedMsg.VehicleID == "" || speedMsg.Speed < 0 {
			log.Warn("Mensaje inválido recibido")
			continue
		}

		// Crear documento para MongoDB
		doc := map[string]interface{}{
			"vehicle_id":   speedMsg.VehicleID,
			"timestamp":    speedMsg.Timestamp,
			"speed":        speedMsg.Speed,
			"processed_at": time.Now(),
		}

		// Guardar en MongoDB
		_, err = collection.InsertOne(ctx, doc)
		if err != nil {
			log.Errorf("Error guardando en MongoDB: %v", err)
			continue
		}

		log.Infof("Mensaje guardado: Vehicle %s, Speed %d km/h",
			speedMsg.VehicleID, speedMsg.Speed)

		// Verificar alertas
		checkAndPublishAlerts(speedMsg, log)
	}
}

func setupMQTTClient(log *logrus.Logger) {
	mqttBroker := getenv("MQTT_BROKER", "mosquitto:1883")
	clientID := fmt.Sprintf("vehicle-worker-%d", time.Now().Unix())

	opts := mqtt.NewClientOptions()
	opts.AddBroker(fmt.Sprintf("tcp://%s", mqttBroker))
	opts.SetClientID(clientID)
	opts.SetAutoReconnect(true)
	opts.SetConnectRetry(true)
	opts.SetConnectRetryInterval(5 * time.Second)

	mqttClient = mqtt.NewClient(opts)

	// Conectar al broker
	if token := mqttClient.Connect(); token.Wait() && token.Error() != nil {
		log.Fatal("Error conectando a MQTT para alertas:", token.Error())
	}
	log.Info("Conectado al broker MQTT para publicar alertas")
}

func checkAndPublishAlerts(speedMsg VehicleSpeedMessage, log *logrus.Logger) {
	// Inicializar estado del vehículo si no existe
	if vehicleStates[speedMsg.VehicleID] == nil {
		vehicleStates[speedMsg.VehicleID] = &VehicleState{
			ConsecutiveExceeded: 0,
		}
	}

	state := vehicleStates[speedMsg.VehicleID]
	now := time.Now()

	// Verificar si excede el límite
	if speedMsg.Speed > speedLimit {
		state.ConsecutiveExceeded++
		state.LastExceeded = now

		// Alerta simple
		alert := AlertMessage{
			VehicleID:   speedMsg.VehicleID,
			AlertType:   "speed_exceeded",
			Speed:       speedMsg.Speed,
			Limit:       speedLimit,
			Timestamp:   speedMsg.Timestamp,
			Message:     fmt.Sprintf("Vehicle %s exceeded speed limit of %d km/h at %d km/h", speedMsg.VehicleID, speedLimit, speedMsg.Speed),
			ProcessedAt: now,
		}

		publishAlert(alert, log)

		// Verificar alerta crítica (3 o más consecutivos)
		if state.ConsecutiveExceeded >= 3 {
			criticalAlert := AlertMessage{
				VehicleID:   speedMsg.VehicleID,
				AlertType:   "critical_speed",
				Speed:       speedMsg.Speed,
				Limit:       speedLimit,
				Timestamp:   speedMsg.Timestamp,
				Message:     fmt.Sprintf("CRITICAL: Vehicle %s exceeded speed limit consecutively %d times", speedMsg.VehicleID, state.ConsecutiveExceeded),
				ProcessedAt: now,
			}

			publishAlert(criticalAlert, log)
			log.Warnf("🚨 ALERTA CRÍTICA: Vehicle %s excedió velocidad %d veces consecutivas", speedMsg.VehicleID, state.ConsecutiveExceeded)
		} else {
			log.Warnf("⚠️ Alerta: Vehicle %s excedió velocidad (%d km/h)", speedMsg.VehicleID, speedMsg.Speed)
		}
	} else {
		// Reset contador si no excede
		state.ConsecutiveExceeded = 0
	}
}

func publishAlert(alert AlertMessage, log *logrus.Logger) {
	alertJSON, err := json.Marshal(alert)
	if err != nil {
		log.Errorf("Error serializando alerta: %v", err)
		return
	}

	topic := "vehicles/alerts"
	token := mqttClient.Publish(topic, 0, false, alertJSON)
	if token.Wait() && token.Error() != nil {
		log.Errorf("Error publicando alerta: %v", token.Error())
		return
	}

	log.Infof("📢 Alerta publicada en %s: %s", topic, alert.Message)
}

func getenv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
