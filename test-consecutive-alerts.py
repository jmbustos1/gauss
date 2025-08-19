#!/usr/bin/env python3
"""
Script para generar alertas consecutivas de velocidad
"""

import paho.mqtt.client as mqtt
import json
import time
from datetime import datetime, timezone

# Configuración MQTT
MQTT_BROKER = "localhost"
MQTT_PORT = 1883
TOPIC = "vehicles/speed"

def on_connect(client, userdata, flags, rc):
    """Callback cuando se conecta al broker"""
    if rc == 0:
        print(f"✅ Conectado al broker MQTT en {MQTT_BROKER}:{MQTT_PORT}")
    else:
        print(f"❌ Error conectando al broker: {rc}")

def on_publish(client, userdata, mid):
    """Callback cuando se publica un mensaje"""
    print(f"📤 Mensaje publicado (ID: {mid})")

def create_speed_message(vehicle_id, speed):
    """Crear un mensaje de velocidad específico"""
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
        
        print("🚗 Generando alertas consecutivas para VEH999...")
        print("Enviando 5 mensajes con velocidad > 60 km/h")
        print("="*50)
        
        # Enviar 5 mensajes consecutivos con velocidad alta
        speeds = [75, 82, 91, 88, 95]  # Todos > 60 km/h
        
        for i, speed in enumerate(speeds, 1):
            message = create_speed_message("VEH999", speed)
            
            # Publicar mensaje
            result = client.publish(TOPIC, json.dumps(message))
            
            if result.rc == mqtt.MQTT_ERR_SUCCESS:
                print(f"📊 Mensaje {i}: VEH999 - {speed} km/h")
            else:
                print(f"❌ Error publicando mensaje: {result.rc}")
            
            # Esperar 3 segundos entre mensajes
            time.sleep(3)
        
        print("✅ Mensajes enviados. Deberías ver:")
        print("   - 5 alertas simples (velocidad > 60)")
        print("   - 1 alerta crítica (3+ consecutivos)")
        print("   - 1 alerta crítica adicional (4+ consecutivos)")
        
        # Esperar un poco para que se procesen
        time.sleep(5)
        
    except KeyboardInterrupt:
        print("\n🛑 Deteniendo envío de mensajes...")
    except Exception as e:
        print(f"❌ Error: {e}")
    finally:
        client.loop_stop()
        client.disconnect()

if __name__ == "__main__":
    main()
