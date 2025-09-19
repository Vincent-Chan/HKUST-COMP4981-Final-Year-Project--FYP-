package util

import (
	"context"
	"encoding/base64"
	"fmt"
	"io"
	"log/slog"
	"os/exec"
	"time"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/mount"
	"github.com/google/uuid"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

type GradeContainer interface {
	Init(logger *slog.Logger) (testcontainers.Container, error)
	Terminate(logger *slog.Logger) error
	ExecuteCommand(cmd []string) (int, string, error)
	InsertFile(srcPath string, destPath string) error
	WriteAsFile(content string, destPath string) error
	ReadFile(srcPath string) (string, error)
}

type DockerGradeContainer struct {
	context   context.Context
	container testcontainers.Container
}

func NewDockerGradeContainer() *DockerGradeContainer {
	return &DockerGradeContainer{}
}

func (d *DockerGradeContainer) Init(logger *slog.Logger) error {
	d.context = context.Background()
	logger.Info("Starting up JDK 17 container...")

	containerName := fmt.Sprintf("jdk17-grader-%s", uuid.New().String())

	container, err := testcontainers.GenericContainer(d.context, testcontainers.GenericContainerRequest{
		ContainerRequest: testcontainers.ContainerRequest{
			Name:       containerName,
			Image:      "fyp24des6/grader:v0",
			Cmd:        []string{"/bin/sh", "-c", "java -version && tail -f /dev/null"}, // to suspend the docker container
			WaitingFor: wait.ForLog("openjdk version \"17").WithStartupTimeout(time.Second * 10),
			LifecycleHooks: []testcontainers.ContainerLifecycleHooks{
				{
					PostReadies: []testcontainers.ContainerHook{
						func(ctx context.Context, container testcontainers.Container) error {
							logger.Info("JDK 17 Container is up and running")
							return nil
						},
					},
				},
			},
			HostConfigModifier: func(hostConfig *container.HostConfig) { // mount the docker socket to run DinD
				hostConfig.Mounts = append(hostConfig.Mounts, mount.Mount{
					Type:   mount.TypeBind,
					Source: "/var/run/docker.sock",
					Target: "/var/run/docker.sock",
				})
			},
		},
		Started: true,
	})

	if err != nil {
		logger.Error("Error in starting up JDK 17 container", slog.String("error", err.Error()))
		return err
	}

	logger.Info("JDK 17 container created successfully")
	d.container = container
	return nil
}

func (d *DockerGradeContainer) Terminate(logger *slog.Logger) {
	logger.Info("Terminating JDK 17 container...")
	err := d.container.Terminate(d.context)
	if err != nil {
		logger.Error("Error in terminating JDK 17 container", slog.String("error", err.Error()))
	}
}

func (d *DockerGradeContainer) ExecuteCommand(cmd []string) (int, string, error) {
	// execute
	exitCode, output, err := d.container.Exec(d.context, cmd)
	if err != nil {
		fmt.Errorf("Error executing command: %v\n", err)
		if exitErr, ok := err.(*exec.ExitError); ok {
			fmt.Errorf("Command exited with non-zero status: %d\n", exitErr.ExitCode())
		}
		return -1, "", err
	}
	// read the output from the Reader
	outputBytes, err := io.ReadAll(output)
	if err != nil {
		fmt.Errorf("Error reading command output: %v\n", err)
		return -1, "", err
	}
	return exitCode, string(outputBytes), nil
}

func (d *DockerGradeContainer) InsertFile(srcPath string, destPath string) error {
	// copy the file into the container
	err := d.container.CopyFileToContainer(d.context, srcPath, destPath, 0755)
	if err != nil {
		fmt.Errorf("Error copying file to container: %v\n", err)
		return err
	}
	return nil
}

func (d *DockerGradeContainer) WriteAsFile(content string, destPath string) error {
	// write the content into the file inside the container
	// use base64 to prevent special character mistakes
	_, _, err := d.ExecuteCommand([]string{"/bin/sh", "-c", fmt.Sprintf("echo '%s' | base64 -d > %s",
		base64.StdEncoding.EncodeToString([]byte(content)),
		destPath)})
	if err != nil {
		fmt.Errorf("Error writing file to container: %v\n", err)
		return err
	}
	return nil
}

func (d *DockerGradeContainer) ReadFile(srcPath string) (string, error) {
	exitCode, output, err := d.ExecuteCommand([]string{"/bin/sh", "-c", fmt.Sprintf("cat %s", srcPath)})
	if err != nil {
		fmt.Errorf("Error reading file from container: %v\n", err)
		return "", err
	}
	if exitCode != 0 {
		fmt.Errorf("Command exited with non-zero status: %d\n", exitCode)
		return "", err
	}
	return output, nil
}
