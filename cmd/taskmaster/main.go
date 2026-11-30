package main

import (
	"context"
	"crypto/tls"
	"flag"
	"fmt"
	"log"
	"net"

	"github.com/WadeCappa/authmaster/pkg/go/authmaster/v1"
	"github.com/WadeCappa/taskmaster/internal/addendums"
	"github.com/WadeCappa/taskmaster/internal/auth"
	"github.com/WadeCappa/taskmaster/internal/blockers"
	"github.com/WadeCappa/taskmaster/internal/categories"
	"github.com/WadeCappa/taskmaster/internal/store"
	"github.com/WadeCappa/taskmaster/internal/tasks"
	"github.com/WadeCappa/taskmaster/pkg/go/tasks/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/credentials/insecure"
)

var (
	port                 = flag.Int("port", 6100, "The server port")
	authHostname         = flag.String("auth-hostname", "localhost:50051", "The hostname for the auth server")
	authConnectionSecure = flag.Bool("auth-conn-secure", false, "Set this flag if the connection to the auth host is through TLS")
	psqlHostname         = flag.String("psql-hostname", "postgres://postgres:pass@postgres:5432/taskmaster_db", "Set this flag to the hostname of your postgres db")
)

func main() {
	flag.Parse()
	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", *port))
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}
	s := grpc.NewServer()

	pool, err := store.NewPool(context.Background(), *psqlHostname)
	if err != nil {
		log.Fatalf("failed to create postgres pool: %v", err)
	}
	defer pool.Close()

	if err := withConnection(*authHostname, *authConnectionSecure, func(ac authmaster.AuthmasterClient) error {
		addendumData := addendums.NewAddendumData(pool)
		blockerData := blockers.NewBlockerData(pool)
		tasksData := tasks.NewTaskData(pool)
		categoryData := categories.NewCategoryData(pool)

		auth := auth.NewAuth(ac)

		tasksServer := tasks.NewServer(tasksData, categoryData, auth)
		taskspb.RegisterTasksServer(s, tasksServer)

		blockersServer := blockers.NewServer(blockerData, tasksData, auth)
		taskspb.RegisterBlockersServer(s, blockersServer)

		addendumsServer := addendums.NewServer(addendumData, tasksData, auth)
		taskspb.RegisterAddendumsServer(s, addendumsServer)

		categoriesServer := categories.NewServer(categoryData, auth)
		taskspb.RegisterCategoriesServer(s, categoriesServer)

		log.Printf("server listening at %v", lis.Addr())
		if err := s.Serve(lis); err != nil {
			log.Fatalf("failed to serve: %v", err)
		}
		return nil
	}); err != nil {
		log.Fatalf("failed to connect to auth server: %v", err)
	}
}

func withConnection(hostname string, secure bool, consumer func(authmaster.AuthmasterClient) error) error {
	var creds credentials.TransportCredentials
	if secure {
		creds = credentials.NewTLS(&tls.Config{})
	} else {
		creds = insecure.NewCredentials()
	}
	conn, err := grpc.NewClient(hostname, grpc.WithTransportCredentials(creds))
	if err != nil {
		return fmt.Errorf("connecting to grpc server: %w", err)
	}
	defer conn.Close()
	if err := consumer(authmaster.NewAuthmasterClient(conn)); err != nil {
		return fmt.Errorf("consuming client: %w", err)
	}
	return nil
}
