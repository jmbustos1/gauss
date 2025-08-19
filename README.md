# Sistema de Monitoreo de Vehículos con MQTT

Sistema minimal para procesar mensajes de velocidad de vehículos usando MQTT, Redis y MongoDB.

## Arquitectura

```
Vehículos → MQTT Broker → MQTT Subscriber → Redis → Vehicle Worker → MongoDB
```

## Componentes

- **Mosquitto MQTT Broker**: Broker MQTT local en puerto 1883
- **MQTT Subscriber**: Servicio que se suscribe a `vehicles/speed`
- **Redis**: Cola de mensajes para desacoplamiento
- **Vehicle Worker**: Procesa mensajes y los guarda en MongoDB
- **MongoDB**: Almacena datos de velocidad de vehículos
- **PostgreSQL**: Datos relacionales (usuarios y vehículos)

## Formato de Mensajes

Los vehículos envían mensajes JSON al tópico `vehicles/speed`:

```json
{
  "vehicle_id": "VEH123",
  "timestamp": "2025-08-14T08:01:00Z",
  "speed": 72
}
```

## Instalación y Uso

### 1. Levantar el sistema

```bash
# Construir y levantar todos los servicios
docker-compose up -d

# Ver logs
docker-compose logs -f
```

### 2. Instalar dependencias para pruebas

```bash
# Instalar cliente MQTT para Python
pip install paho-mqtt
```

### 3. Probar el sistema

```bash
# Enviar mensajes de prueba
python3 test-mqtt.py
```

### 4. Consultar datos

```bash
# Ver estadísticas
./scripts/vehicle-queries.sh stats

# Ver mensajes recientes
./scripts/vehicle-queries.sh recent

# Ver vehículos únicos
./scripts/vehicle-queries.sh vehicles

# Ver velocidades altas
./scripts/vehicle-queries.sh speed_high

# Ver mensajes de un vehículo específico
./scripts/vehicle-queries.sh vehicle_specific VEH123
```

## Servicios

| Servicio | Puerto | Descripción |
|----------|--------|-------------|
| Mosquitto | 1883 | Broker MQTT |
| Redis | 6379 | Cola de mensajes |
| MongoDB | 27017 | Base de datos NoSQL |
| PostgreSQL | 5432 | Base de datos SQL |

## Estructura de Archivos

```
.
├── docker-compose.yml          # Orquestación de servicios
├── mosquitto/                  # Configuración del broker MQTT
├── backend/
│   ├── mqtt-subscriber-minimal/ # Suscriptor MQTT
│   └── vehicle-worker-minimal/  # Worker de procesamiento
├── scripts/
│   ├── init-simple.sql         # Inicialización PostgreSQL
│   ├── mongo-init.js           # Inicialización MongoDB
│   └── vehicle-queries.sh      # Consultas MongoDB
└── test-mqtt.py               # Script de prueba
```

## Desarrollo

### Agregar nuevos servicios

1. Crear directorio en `backend/`
2. Agregar `Dockerfile` y código Go
3. Actualizar `docker-compose.yml`

### Modificar esquemas de datos

- **MongoDB**: Editar `scripts/mongo-init.js`
- **PostgreSQL**: Editar `scripts/init-simple.sql`

## Próximos Pasos

- [ ] Implementar alertas de velocidad
- [ ] Agregar autenticación MQTT
- [ ] Dashboard web para visualización
- [ ] API REST para consultas
- [ ] Configuración de límites de velocidad por vehículo
