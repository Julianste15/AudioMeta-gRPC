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
	pb "servidor.local/grpc-servidor/serviciosCancion"
)

const serverAddr = "localhost:50053" // server listens here

func mostrarRespuesta(objRespuesta pb.RespuestaMetadataAudioDTO) {
	switch objRespuesta.Codigo {
	case 200:
		fmt.Printf("\n %s", objRespuesta.Mensaje)
		audio := objRespuesta.ObjAudio

		fmt.Printf("El titulo es %s", audio.GetTitulo())
		fmt.Printf("la duracion es %d", audio.GetDuracion())
		fmt.Printf("El tipo es %s", audio.GetTipo())
		fmt.Printf("El audio esta disponible %t", audio.GetDisponible())

		fmt.Printf("\n")
	case 404:
		fmt.Println(objRespuesta.Mensaje)
	}
}

func main() {
	conn, err := grpc.Dial(serverAddr, grpc.WithInsecure())
	if err != nil {
		fmt.Printf("No se pudo conectar: %v\n", err)
		return
	}
	defer conn.Close()

	c := pb.NewServiciosCancionesClient(conn)

	reader := bufio.NewReader(os.Stdin)
	fmt.Printf("\nIngrese el titulo del audio a bucar:")
	tituloLeido, _ := reader.ReadString('\n')
	tituloLeido = strings.TrimSpace(tituloLeido)

	objPeticion := &pb.PeticionDTO{Titulo: tituloLeido}

	// crear contexto justo antes de la llamada para que el tiempo de entrada
	// no consuma la ventana de deadline
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*5)
	defer cancel()

	res, err := c.BuscarAudio(ctx, objPeticion)
	if err != nil {
		// convertir error gRPC a status para revisar el código
		if st, ok := grpcStatus.FromError(err); ok && st.Code() == codes.NotFound {
			fmt.Printf("\nCodigo:404 Mensaje:%s\n", st.Message())
			return
		}
		fmt.Printf("Error en la llamada gRPC:%v", err)
		return
	}

	fmt.Printf("\nMensaje:%s", res.Mensaje)
	fmt.Printf("\nCodigo:%d", res.Codigo)
	if res.Codigo == 200 {
		fmt.Printf("\nAudio:%s,Duracion: %d, Tipo: %s, Disponible: %v\n",
			res.ObjAudio.Titulo,
			res.ObjAudio.Duracion,
			res.ObjAudio.Tipo,
			res.ObjAudio.Disponible,
		)
	}
	fmt.Println()
}
