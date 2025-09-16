package main

import (
	"context"
	"encoding/json"
	"fmt"
	"google.golang.org/grpc"
	pb "id.pandz/learn/grpc-sample/student"
	"io/ioutil"
	"log"
	"net"
	"sync"
)

type studentServer struct {
	pb.UnimplementedDataStudentServer
	mu       sync.Mutex
	students []*pb.Student
}

func (s *studentServer) FindStudentByEmail(context context.Context, student *pb.Student) (*pb.Student, error) {
	for _, v := range s.students {
		if v.Email == student.Email {
			return v, nil
		}
	}
	return nil, nil
}

func (s *studentServer) loadData() {
	data, err := ioutil.ReadFile("server/data/data.json")
	if err != nil {
		log.Fatalln("Error loading data: " + err.Error())
	}

	if err := json.Unmarshal(data, &s.students); err != nil {
		log.Fatalln("Error marshal d teach: " + err.Error())
	}
}

func newServer() *studentServer {
	s := studentServer{}
	s.loadData()
	return &s
}

func main() {
	listen, err := net.Listen("tcp", ":1200")
	if err != nil {
		log.Fatalln("Error listening: " + err.Error())
	}

	grpc := grpc.NewServer()
	pb.RegisterDataStudentServer(grpc, newServer())

	fmt.Print("Listening on port 1200")
	if err := grpc.Serve(listen); err != nil {
		log.Fatalln("Error serving: " + err.Error())
	}
}
