package main

import (
	"context"
	"log"
	"net"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	grpcStatus "google.golang.org/grpc/status"
	"servidor.local/grpc-servidor/modelos"
	"servidor.local/grpc-servidor/servicios"
	alias "servidor.local/grpc-servidor/serviciosCancion"
)

var vectorMetadataAudios = make([]modelos.MetadataAudio, 5)

// Estructura que implementa el servicio
type servidorCanciones struct {
	alias.UnimplementedServiciosCancionesServer
}

// Implementación del procedimiento remoto buscarAudio
func (s *servidorCanciones) BuscarAudio(ctx context.Context, req *alias.PeticionDTO) (*alias.RespuestaMetadataAudioDTO, error) {

	titulo := req.GetTitulo()
	resp := servicios.BuscarAudio(titulo, vectorMetadataAudios)

	// si no se encontró devolvemos un error gRPC con código NotFound
	if resp.Codigo == 404 {
		return nil, grpcStatus.Errorf(codes.NotFound, resp.Mensaje)
	}

	// de lo contrario armamos la respuesta normal con código 200
	var respuesta alias.RespuestaMetadataAudioDTO
	respuesta.Codigo = int32(resp.Codigo)
	respuesta.Mensaje = resp.Mensaje
	respuesta.ObjAudio = &alias.MetadataAudio{
		Titulo:     resp.ObjAudio.GetTitulo(),
		Duracion:   int32(resp.ObjAudio.GetDuracion()),
		Tipo:       resp.ObjAudio.GetTipo(),
		Disponible: resp.ObjAudio.GetDisponible(),
	}

	return &respuesta, nil
}

func main() {

	listener, err := net.Listen("tcp", ":50053")
	if err != nil {
		log.Fatalf("Error al abrir el puerto: %v", err)
	}

	// Crear servidor gRPC
	grpcServer := grpc.NewServer()

	// Registrar el servicio
	alias.RegisterServiciosCancionesServer(grpcServer, &servidorCanciones{})

	// Cargar canciones en el vector
	servicios.CargarMetadataAudios(vectorMetadataAudios)

	// Iniciar el servidor
	log.Println("Servidor gRPC escuchando en puerto 50053...")
	if err := grpcServer.Serve(listener); err != nil {
		log.Fatalf("Error al iniciar el servidor: %v", err)
	}
}
