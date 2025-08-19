// Script de inicialización para MongoDB
// Base de datos para datos de vehículos

// Crear base de datos
db = db.getSiblingDB('vehicle_data');

// Crear usuario para la aplicación
db.createUser({
    user: 'vehicle_app',
    pwd: 'vehicle_app_password',
    roles: [
        {
            role: 'readWrite',
            db: 'vehicle_data'
        }
    ]
});

// Crear colección de velocidades de vehículos
db.createCollection('vehicle_speeds', {
    validator: {
        $jsonSchema: {
            bsonType: 'object',
            required: ['vehicle_id', 'timestamp', 'speed'],
            properties: {
                vehicle_id: {
                    bsonType: 'string',
                    description: 'ID del vehículo - requerido'
                },
                timestamp: {
                    bsonType: 'string',
                    description: 'Timestamp de la lectura - requerido'
                },
                speed: {
                    bsonType: 'int',
                    minimum: 0,
                    maximum: 300,
                    description: 'Velocidad en km/h - requerido'
                },
                processed_at: {
                    bsonType: 'date',
                    description: 'Timestamp de procesamiento'
                }
            }
        }
    }
});

// Crear colección de eventos de vehículos
db.createCollection('vehicle_events', {
    validator: {
        $jsonSchema: {
            bsonType: 'object',
            required: ['vehicle_id', 'timestamp', 'event_type'],
            properties: {
                vehicle_id: {
                    bsonType: 'string',
                    description: 'ID del vehículo - requerido'
                },
                timestamp: {
                    bsonType: 'date',
                    description: 'Timestamp del evento - requerido'
                },
                event_type: {
                    bsonType: 'string',
                    enum: ['speed_limit_exceeded', 'vehicle_started', 'vehicle_stopped', 'error', 'warning', 'info'],
                    description: 'Tipo de evento - requerido'
                },
                message: {
                    bsonType: 'string',
                    description: 'Mensaje del evento'
                },
                metadata: {
                    bsonType: 'object',
                    description: 'Metadatos adicionales del evento'
                }
            }
        }
    }
});

// Crear índices para optimizar consultas
db.vehicle_speeds.createIndex({ "vehicle_id": 1, "timestamp": -1 });
db.vehicle_speeds.createIndex({ "timestamp": -1 });
db.vehicle_speeds.createIndex({ "speed": 1 });

db.vehicle_events.createIndex({ "vehicle_id": 1, "timestamp": -1 });
db.vehicle_events.createIndex({ "event_type": 1, "timestamp": -1 });
db.vehicle_events.createIndex({ "timestamp": -1 });

// Crear índices TTL para limpiar datos antiguos (opcional)
// db.vehicle_speeds.createIndex({ "processed_at": 1 }, { expireAfterSeconds: 7776000 }); // 90 días
// db.vehicle_events.createIndex({ "timestamp": 1 }, { expireAfterSeconds: 2592000 }); // 30 días

print('MongoDB inicializado correctamente para vehículos');
