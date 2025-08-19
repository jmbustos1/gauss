#!/usr/bin/env python3
"""
Script para escuchar alertas MQTT de vehículos
"""

import paho.mqtt.client as mqtt
import json
from datetime import datetime

# Configuración MQTT
MQTT_BROKER = "localhost"
MQTT_PORT = 1883
ALERTS_TOPIC = "vehicles/alerts"

def on_connect(client, userdata, flags, rc):
    """Callback cuando se conecta al broker"""
    if rc == 0:
        print(f"✅ Conectado al broker MQTT en {MQTT_BROKER}:{MQTT_PORT}")
        print(f"🎧 Escuchando alertas en: {ALERTS_TOPIC}")
    else:
        print(f"❌ Error conectando al broker: {rc}")

def on_message(client, userdata, msg):
    """Callback cuando llega un mensaje"""
    try:
        alert = json.loads(msg.payload.decode())
        
        # Formatear timestamp
        timestamp = datetime.fromisoformat(alert['timestamp'].replace('Z', '+00:00'))
        formatted_time = timestamp.strftime("%H:%M:%S")
        
        # Mostrar alerta según el tipo
        if alert['alert_type'] == 'critical_speed':
            print(f"🚨 ALERTA CRÍTICA [{formatted_time}]")
            print(f"   Vehículo: {alert['vehicle_id']}")
            print(f"   Velocidad: {alert['speed']} km/h (Límite: {alert['limit']} km/h)")
            print(f"   Mensaje: {alert['message']}")
            print("   " + "="*50)
        else:
            print(f"⚠️  ALERTA [{formatted_time}]")
            print(f"   Vehículo: {alert['vehicle_id']}")
            print(f"   Velocidad: {alert['speed']} km/h (Límite: {alert['limit']} km/h)")
            print(f"   Mensaje: {alert['message']}")
            print("   " + "-"*30)
            
    except json.JSONDecodeError as e:
        print(f"❌ Error decodificando alerta: {e}")
    except Exception as e:
        print(f"❌ Error procesando alerta: {e}")

def main():
    # Crear cliente MQTT
    client = mqtt.Client()
    client.on_connect = on_connect
    client.on_message = on_message
    
    try:
        # Conectar al broker
        client.connect(MQTT_BROKER, MQTT_PORT, 60)
        
        # Suscribirse al tópico de alertas
        client.subscribe(ALERTS_TOPIC)
        
        print("🚨 Sistema de Alertas de Vehículos")
        print("Presiona Ctrl+C para salir")
        print("="*50)
        
        # Mantener conexión
        client.loop_forever()
        
    except KeyboardInterrupt:
        print("\n🛑 Deteniendo escucha de alertas...")
    except Exception as e:
        print(f"❌ Error: {e}")
    finally:
        client.disconnect()

if __name__ == "__main__":
    main()
