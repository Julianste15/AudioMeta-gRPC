package main

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	grpcStatus "google.golang.org/grpc/status"
	pb "servidor.local/grpc-servidor/serviciosCancion" // ruta generada por protoc
)

func main() {
	// Conectar al servidor gRPC (localhost:50053)
	conn, err := grpc.Dial("localhost:50053", grpc.WithInsecure())
	if err != nil {
		fmt.Printf("No se pudo conectar: %v", err)
		return
	}
	defer conn.Close()

	// Crear cliente
	c := pb.NewServiciosCancionesClient(conn)
	//Se captura el titulo del audio a buscar
	reader := bufio.NewReader(os.Stdin)
	fmt.Printf("\nIngrese el titulo del audio a buscar:")
	tituloLeido, _ := reader.ReadString('\n')
	tituloLeido = strings.TrimSpace(tituloLeido)
	//Se crea un objeto de tipo DTO que contiene el título del audio a buscar
	objPeticion := &pb.PeticionDTO{Titulo: tituloLeido}

	// Contexto con timeout creado justo antes de la llamada remota
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*20)
	defer cancel()

	// Llamada al procedimiento remoto buscarAudio
	resp, err := c.BuscarAudio(ctx, objPeticion)
	if err != nil {
		if st, ok := grpcStatus.FromError(err); ok && st.Code() == codes.NotFound {
			fmt.Printf("\nCodigo:404 Mensaje:%s\n", st.Message())
			return
		}
		fmt.Printf("Error en la llamada gRPC: %v", err)
		return
	}
	// Impresión de la respuesta
	fmt.Printf(" \nMensaje:%s", resp.Mensaje)
	fmt.Printf("\nCodigo:%d", resp.Codigo)
	if resp.Codigo == 200 {
		fmt.Printf("\nAudio: %s, Duracion: %d, Tipo:%s, Disponible:%v\n",
			resp.ObjAudio.Titulo,
			resp.ObjAudio.Duracion,
			resp.ObjAudio.Tipo,
			resp.ObjAudio.Disponible,
		)
	}
	fmt.Println()
}
