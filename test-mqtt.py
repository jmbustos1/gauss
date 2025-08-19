#!/usr/bin/env python3
"""
Script de prueba para enviar mensajes MQTT de velocidad de vehículos
"""

import paho.mqtt.client as mqtt
import json
import time
import random
from datetime import datetime, timezone

# Configuración MQTT
MQTT_BROKER = "localhost"
MQTT_PORT = 1883
TOPIC = "vehicles/speed"

# Vehículos de prueba
VEHICLES = ["VEH123", "VEH456", "VEH789", "VEH101", "VEH202"]

def on_connect(client, userdata, flags, rc):
    """Callback cuando se conecta al broker"""
    if rc == 0:
        print(f"✅ Conectado al broker MQTT en {MQTT_BROKER}:{MQTT_PORT}")
    else:
        print(f"❌ Error conectando al broker: {rc}")

def on_publish(client, userdata, mid):
    """Callback cuando se publica un mensaje"""
    print(f"📤 Mensaje publicado (ID: {mid})")

def create_speed_message(vehicle_id):
    """Crear un mensaje de velocidad aleatorio"""
    speed = random.randint(20, 120)  # Velocidad entre 20 y 120 km/h
    timestamp = datetime.now(timezone.utc).isoformat()
    
    return {
        "vehicle_id": vehicle_id,
        "timestamp": timestamp,
        "speed": speed
    }

def main():
    # Crear cliente MQTT
    client = mqtt.Client()
    client.on_connect = on_connect
    client.on_publish = on_publish
    
    try:
        # Conectar al broker
        client.connect(MQTT_BROKER, MQTT_PORT, 60)
        client.loop_start()
        
        print("🚗 Iniciando envío de mensajes de velocidad...")
        print("Presiona Ctrl+C para detener")
        
        message_count = 0
        
        while True:
            # Seleccionar vehículo aleatorio
            vehicle_id = random.choice(VEHICLES)
            
            # Crear mensaje
            message = create_speed_message(vehicle_id)
            
            # Publicar mensaje
            result = client.publish(TOPIC, json.dumps(message))
            
            if result.rc == mqtt.MQTT_ERR_SUCCESS:
                message_count += 1
                print(f"📊 Mensaje {message_count}: {vehicle_id} - {message['speed']} km/h")
            else:
                print(f"❌ Error publicando mensaje: {result.rc}")
            
            # Esperar entre mensajes
            time.sleep(2)
            
    except KeyboardInterrupt:
        print("\n🛑 Deteniendo envío de mensajes...")
    except Exception as e:
        print(f"❌ Error: {e}")
    finally:
        client.loop_stop()
        client.disconnect()
        print(f"✅ Total de mensajes enviados: {message_count}")

if __name__ == "__main__":
    main()
