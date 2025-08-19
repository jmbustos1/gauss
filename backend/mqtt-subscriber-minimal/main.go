package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
	"github.com/go-redis/redis/v8"
	"github.com/sirupsen/logrus"
)

// VehicleSpeedMessage estructura del mensaje de velocidad
type VehicleSpeedMessage struct {
	VehicleID string `json:"vehicle_id"`
	Timestamp string `json:"timestamp"`
	Speed     int    `json:"speed"`
}

func main() {
	log := logrus.New()
	log.Info("MQTT Subscriber iniciado")

	// Redis
	redisClient := redis.NewClient(&redis.Options{
		Addr: getenv("REDIS_URL", "redis:6379"),
	})
	defer redisClient.Close()

	// Verificar Redis
	ctx := context.Background()
	if err := redisClient.Ping(ctx).Err(); err != nil {
		log.Fatal("Error Redis:", err)
	}

	// Configuración MQTT
	mqttBroker := getenv("MQTT_BROKER", "mosquitto:1883")
	clientID := fmt.Sprintf("vehicle-subscriber-%d", time.Now().Unix())

	opts := mqtt.NewClientOptions()
	opts.AddBroker(fmt.Sprintf("tcp://%s", mqttBroker))
	opts.SetClientID(clientID)
	opts.SetAutoReconnect(true)
	opts.SetConnectRetry(true)
	opts.SetConnectRetryInterval(5 * time.Second)

	// Crear cliente MQTT
	client := mqtt.NewClient(opts)

	// Conectar al broker
	if token := client.Connect(); token.Wait() && token.Error() != nil {
		log.Fatal("Error conectando a MQTT:", token.Error())
	}
	log.Info("Conectado al broker MQTT")

	// Suscribirse al tópico de velocidad
	topic := "vehicles/speed"
	if token := client.Subscribe(topic, 0, func(client mqtt.Client, msg mqtt.Message) {
		handleSpeedMessage(msg, redisClient, log)
	}); token.Wait() && token.Error() != nil {
		log.Fatal("Error suscribiéndose:", token.Error())
	}
	log.Infof("Suscrito al tópico: %s", topic)

	// Señales para cerrar
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	<-sigChan
	log.Info("Cerrando MQTT Subscriber...")
	client.Disconnect(250)
}

func handleSpeedMessage(msg mqtt.Message, redisClient *redis.Client, log *logrus.Logger) {
	payload := string(msg.Payload())
	log.Infof("Mensaje recibido en %s: %s", msg.Topic(), payload)

	// Parsear el mensaje JSON
	var speedMsg VehicleSpeedMessage
	if err := json.Unmarshal(msg.Payload(), &speedMsg); err != nil {
		log.Errorf("Error parseando JSON: %v", err)
		return
	}

	// Validar el mensaje
	if speedMsg.VehicleID == "" || speedMsg.Speed < 0 {
		log.Warn("Mensaje inválido recibido")
		return
	}

	// Enviar a Redis (mantener el desacoplamiento)
	ctx := context.Background()
	if err := redisClient.LPush(ctx, "vehicle_speed_messages", payload).Err(); err != nil {
		log.Errorf("Error enviando a Redis: %v", err)
		return
	}

	log.Infof("Mensaje de velocidad procesado: Vehicle %s, Speed %d km/h",
		speedMsg.VehicleID, speedMsg.Speed)
}

func getenv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
