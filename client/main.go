package main

import (
	"fmt"
	"golang.org/x/net/context"
	"google.golang.org/grpc"
	pb "id.pandz/learn/grpc-sample/student"
	"log"
	"time"
)

func getDataStudent(client pb.DataStudentClient, email string) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	s := pb.Student{Email: email}
	student, err := client.FindStudentByEmail(ctx, &s)
	if err != nil {
		log.Fatalf("failed to find student: %v", err)
	}

	fmt.Print(student)
}

func main() {
	var opts []grpc.DialOption

	opts = append(opts, grpc.WithInsecure())
	opts = append(opts, grpc.WithBlock())

	conn, err := grpc.Dial(":1200", opts...)
	if err != nil {
		log.Fatalf("failed to dial: %v", err)
	}

	client := pb.NewDataStudentClient(conn)
	getDataStudent(client, "fufufafa@danantara.id")

}
