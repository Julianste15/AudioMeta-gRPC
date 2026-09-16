# AudioMeta-gRPC 🎵

> Servicio ligero de metadatos de audio con gRPC en Go: búsqueda por título sobre HTTP/2.

**🇪🇸 Español:** Cliente y servidor en Go comunicados por gRPC (HTTP/2, Protocol Buffers, puerto 50053) que permiten buscar la información de una pista de audio (título, duración, tipo, disponibilidad) simplemente con su nombre. Desarrollado para la asignatura de Sistemas Distribuidos.

**🇺🇸 English:** A lightweight Go client–server pair communicating over gRPC (HTTP/2, Protocol Buffers, port 50053) to look up audio-track metadata (title, duration, type, availability) by title alone. Built for the Distributed Systems course.

---

Este proyecto es un servicio de consulta de metadatos de audio basado en el protocolo **gRPC**. Permite a los clientes buscar información detallada sobre pistas de audio (título, duración, tipo, disponibilidad) enviando simplemente el título de la canción.

## 🚀 Características

- **Protocolo:** gRPC (Google Remote Procedure Call).
- **Transporte:** HTTP/2 sobre TCP/IP.
- **Serialización:** Protocol Buffers (proto3).
- **Puerto por defecto:** `50053`.
- **Estructura:** Arquitectura cliente-servidor en Go.

## 🛠️ Tecnologías utilizadas

- [Go (Golang)](https://golang.org/)
- [gRPC](https://grpc.io/)
- [Protocol Buffers](https://developers.google.com/protocol-buffers)

## 📂 Estructura del Proyecto

```text
proyecto/
├── cliente/           # Implementación del cliente gRPC
│   ├── cliente.go     # Lógica principal del cliente
│   └── vistas/        # Interfaz de usuario o lógica de presentación
└── servidor/          # Implementación del servidor gRPC
    ├── servicios.proto # Definición del servicio y mensajes
    ├── modelos/       # Modelos de datos
    ├── servicios/     # Lógica de los servicios
    └── serviciosCancion/ # Código generado por protoc
```

## 📝 Definición del Servicio (Protocol Buffers)

El servicio `serviciosCanciones` define el siguiente método:

```protobuf
service serviciosCanciones {
  rpc buscarAudio(PeticionDTO) returns (RespuestaMetadataAudioDTO);
}
```

### Mensajes principales:
- **PeticionDTO:** Contiene el `titulo` del audio a buscar.
- **RespuestaMetadataAudioDTO:** Contiene un mensaje de estado, un código de respuesta y el objeto `MetadataAudio` si se encuentra.

## ⚙️ Instalación y Ejecución

### Requisitos previos
- Go instalado (versión 1.18+)
- Compilador de Protocol Buffers (`protoc`)
- Plugins de Go para gRPC (`protoc-gen-go` y `protoc-gen-go-grpc`)

### 1. Iniciar el Servidor
Navega a la carpeta del servidor e inicia el servicio:
```bash
cd proyecto/servidor
go run . 
```
*El servidor comenzará a escuchar en el puerto `50053`.*

### 2. Ejecutar el Cliente
En una nueva terminal, navega a la carpeta del cliente:
```bash
cd proyecto/cliente
go run cliente.go
```

## 📡 Detalles de Comunicación

- **Puerto:** `50053`
- **Protocolo de Red:** TCP/IP
- **Protocolo de Aplicación:** HTTP/2 (requerido por gRPC para streaming y eficiencia)
- **Carga Útil:** Binaria (Protobuf), lo que garantiza rapidez y menor consumo de ancho de banda.

---
Proyectado para la asignatura de **Sistemas Distribuidos**.
