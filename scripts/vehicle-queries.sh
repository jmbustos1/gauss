#!/bin/bash

# Script para consultar MongoDB del proyecto de vehículos
# Uso: ./vehicle-queries.sh [comando]

MONGO_CMD="docker exec vehicle_mongodb mongosh --username vehicle_admin --password vehicle_password --authenticationDatabase admin vehicle_data"

case $1 in
    "count")
        echo "📊 Total de mensajes de velocidad recibidos:"
        $MONGO_CMD --eval "db.vehicle_speeds.find().count()"
        ;;
    "all")
        echo "📋 Todos los mensajes de velocidad:"
        $MONGO_CMD --eval "db.vehicle_speeds.find().pretty()"
        ;;
    "events")
        echo "📝 Eventos del sistema:"
        $MONGO_CMD --eval "db.vehicle_events.find().sort({timestamp: -1}).pretty()"
        ;;
    "vehicles")
        echo "🚗 Vehículos únicos:"
        $MONGO_CMD --eval "db.vehicle_speeds.distinct('vehicle_id')"
        ;;
    "stats")
        echo "📈 Estadísticas por vehículo:"
        $MONGO_CMD --eval "db.vehicle_speeds.aggregate([{\$group: {_id: '\$vehicle_id', count: {\$sum: 1}, avgSpeed: {\$avg: '\$speed'}, maxSpeed: {\$max: '\$speed'}, lastSeen: {\$max: '\$processed_at'}}}]).pretty()"
        ;;
    "recent")
        echo "🕐 Mensajes recientes (últimos 5):"
        $MONGO_CMD --eval "db.vehicle_speeds.find().sort({processed_at: -1}).limit(5).pretty()"
        ;;
    "speed_high")
        echo "🏎️ Vehículos con velocidad alta (> 100 km/h):"
        $MONGO_CMD --eval "db.vehicle_speeds.find({speed: {\$gt: 100}}).sort({speed: -1}).pretty()"
        ;;
    "speed_low")
        echo "🐌 Vehículos con velocidad baja (< 30 km/h):"
        $MONGO_CMD --eval "db.vehicle_speeds.find({speed: {\$lt: 30}}).sort({speed: 1}).pretty()"
        ;;
    "vehicle_specific")
        if [ -z "$2" ]; then
            echo "❌ Debes especificar un vehicle_id"
            echo "Ejemplo: ./vehicle-queries.sh vehicle_specific VEH123"
        else
            echo "🚗 Mensajes del vehículo $2:"
            $MONGO_CMD --eval "db.vehicle_speeds.find({vehicle_id: '$2'}).sort({processed_at: -1}).limit(10).pretty()"
        fi
        ;;
    *)
        echo "🔧 Comandos disponibles:"
        echo "  count           - Total de mensajes"
        echo "  all             - Todos los mensajes"
        echo "  events          - Eventos del sistema"
        echo "  vehicles        - Vehículos únicos"
        echo "  stats           - Estadísticas por vehículo"
        echo "  recent          - Mensajes recientes"
        echo "  speed_high      - Velocidades altas (> 100 km/h)"
        echo "  speed_low       - Velocidades bajas (< 30 km/h)"
        echo "  vehicle_specific <id> - Mensajes de un vehículo específico"
        echo ""
        echo "Ejemplos:"
        echo "  ./vehicle-queries.sh count"
        echo "  ./vehicle-queries.sh vehicle_specific VEH123"
        ;;
esac
