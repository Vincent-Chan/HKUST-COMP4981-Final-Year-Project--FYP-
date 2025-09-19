package setup

import (
	"bufio"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"time"

	"github.com/2024-25-FYP-DES6/simulated-backend/internal/client"
	"github.com/2024-25-FYP-DES6/simulated-backend/internal/config"
	"github.com/2024-25-FYP-DES6/simulated-backend/internal/hasura"
	"github.com/2024-25-FYP-DES6/simulated-backend/internal/minio"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
	"github.com/spf13/viper"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

func ComposeStack(ctx context.Context, logger *slog.Logger) error {
	creds, configErr := config.GenerateSimulationConfigToViper(ctx, logger)
	if configErr != nil {
		return configErr
	}
	stack := map[string]testcontainers.Container{}
	logger.Info("Starting up Postgres container...")
	var err error
	_, err = testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: testcontainers.ContainerRequest{
			Name:         "postgres-paice-dev",
			Image:        "postgres:16.3",
			ExposedPorts: []string{"5432/tcp"},
			WaitingFor: wait.ForAll(
				wait.ForExec([]string{"pg_isready", "-U", "postgres"}).WithStartupTimeout(time.Second*10),
				wait.ForLog("database system is ready to accept connections").WithStartupTimeout(time.Second*10),
			),
			Env: map[string]string{
				"POSTGRES_USER":     "postgres",
				"POSTGRES_PASSWORD": creds.PostgresPassword,
			},
			LifecycleHooks: []testcontainers.ContainerLifecycleHooks{
				{
					PostReadies: []testcontainers.ContainerHook{
						func(ctx context.Context, container testcontainers.Container) error {
							port, err := container.MappedPort(ctx, "5432/tcp")
							if err != nil {
								return err
							}
							logger.Info(fmt.Sprintf("Postgres Container is up and running at postgres://postgres:...@localhost:%v", port.Int()))
							stack["postgres"] = container
							return nil
						},
					},
				},
			},
		},
		Started: true,
	})
	if err != nil {
		logger.Error("Error in starting up Postgres container", slog.String("error", err.Error()))
		return err
	}

	postgresIp, err := stack["postgres"].ContainerIP(ctx)
	if err != nil {
		logger.Error("Error in getting Postgres container IP", slog.String("error", err.Error()))
		return err
	}
	postgresConnectionString := fmt.Sprintf("postgres://postgres:%v@%v:5432/postgres", creds.PostgresPassword, postgresIp)

	logger.Info("Starting up Hasura container...")
	_, err = testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: testcontainers.ContainerRequest{
			Name:         "hasura-paice-dev",
			Image:        "hasura/graphql-engine:v2.45.1",
			ExposedPorts: []string{"8080/tcp"},
			WaitingFor:   wait.ForHTTP("/healthz").WithStatusCodeMatcher(func(status int) bool { return status == 200 }).WithStartupTimeout(time.Second * 10),
			Env: map[string]string{
				"HASURA_GRAPHQL_DATABASE_URL":   postgresConnectionString,
				"HASURA_GRAPHQL_ENABLE_CONSOLE": "true",
				"HASURA_GRAPHQL_ADMIN_SECRET":   creds.HasuraAdminSecret,
				"PG_DATABASE_URL":               postgresConnectionString,
			},
			LifecycleHooks: []testcontainers.ContainerLifecycleHooks{
				{
					PostReadies: []testcontainers.ContainerHook{
						func(ctx context.Context, container testcontainers.Container) error {
							port, err := container.MappedPort(ctx, "8080")
							if err != nil {
								return err
							}
							logger.Info(fmt.Sprintf("Hasura Container is up and running at http://localhost:%v", port.Int()))
							stack["hasura"] = container
							hasuraEndpoint, err := container.Endpoint(ctx, "")
							if err != nil {
								return err
							}
							viper.Set("hasura.endpoint", fmt.Sprintf("http://%v", hasuraEndpoint))
							viper.Set("hasura.admin_secret", creds.HasuraAdminSecret)
							return nil
						},
					},
				},
			},
		},
		Started: true,
	})
	if err != nil {
		logger.Error("Error in starting up Hasura container", slog.String("error", err.Error()))
		return err
	}

	logger.Info("Starting up Minio container...")
	_, err = testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: testcontainers.ContainerRequest{
			Name:         "minio-paice-dev",
			Image:        "minio/minio:RELEASE.2024-07-16T23-46-41Z",
			ExposedPorts: []string{"9000/tcp", "9001/tcp"},
			Env: map[string]string{
				"MINIO_ROOT_USER":     creds.MinioAccessKey,
				"MINIO_ROOT_PASSWORD": creds.MinioSecretKey,
			},
			Cmd:        []string{"server", "/data", "--console-address", ":9001"},
			WaitingFor: wait.ForHTTP("/minio/health/live").WithPort("9000").WithStartupTimeout(time.Second * 10),
			LifecycleHooks: []testcontainers.ContainerLifecycleHooks{
				{
					PostReadies: []testcontainers.ContainerHook{
						func(ctx context.Context, container testcontainers.Container) error {
							minioPublicEndpoint, err := container.PortEndpoint(ctx, "9000", "")
							if err != nil {
								return err
							}
							minioConsoleEndpoint, err := container.PortEndpoint(ctx, "9001", "")
							if err != nil {
								return err
							}
							logger.Info(fmt.Sprintf("Minio Container is up and running at %v and console running at %v", minioPublicEndpoint, minioConsoleEndpoint))
							stack["minio"] = container
							viper.Set("minio.endpoint", minioPublicEndpoint)
							viper.Set("minio.console_endpoint", minioConsoleEndpoint)
							viper.Set("minio.access_key", creds.MinioAccessKey)
							viper.Set("minio.secret_key", creds.MinioSecretKey)
							return nil
						},
					},
				},
			},
		},
		Started: true,
	})

	if err != nil {
		return err
	}

	logger.Info("Containers created successfully")

	// logger.Info("Starting up Hasura migration container...")
	// hasuraIp, err := stack["hasura"].ContainerIP(ctx)
	// if err != nil {
	// 	return err
	// }
	// hasuraPath, err := filepath.Abs(filepath.Join(".", "hasura"))
	// if err != nil {
	// 	return err
	// }
	// hasuraMigrationContainer, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
	// 	ContainerRequest: testcontainers.ContainerRequest{
	// 		Name:  "hasura-migrate-paice-dev",
	// 		Image: "hasura/graphql-engine:v2.41.0.cli-migrations-v3",
	// 		Env: map[string]string{
	// 			"HASURA_GRAPHQL_METADATA_DATABASE_URL": postgresConnectionString,
	// 			"HASURA_GRAPHQL_ENABLE_CONSOLE":        "true",
	// 			"PG_DATABASE_URL":                      postgresConnectionString,
	// 			"HASURA_GRAPHQL_ADMIN_SECRET":          creds.HasuraAdminSecret,
	// 			"HASURA_GRAPHQL_VERSION":               "3",
	// 			"HASURA_GRAPHQL_ENDPOINT":              fmt.Sprintf("http://%s:8080", hasuraIp),
	// 			"HASURA_GRAPHQL_METADATA_DIR":          "/metadata",
	// 			"HASURA_GRAPHQL_MIGRATIONS_DIR":        "/migrations",
	// 			"HASURA_GRAPHQL_SEEDS_DIR":             "/seeds",
	// 			"HASURA_GRAPHQL_DATABASE_URL":          postgresConnectionString,
	// 		},
	// 		ExposedPorts: []string{"8080/tcp"},
	// 		Files: []testcontainers.ContainerFile{
	// 			{
	// 				HostFilePath:      filepath.Join(hasuraPath, "migrations"),
	// 				ContainerFilePath: "/migrations",
	// 				FileMode:          0o755,
	// 			},
	// 			{
	// 				HostFilePath:      filepath.Join(hasuraPath, "metadata"),
	// 				ContainerFilePath: "/metadata",
	// 				FileMode:          0o755,
	// 			},
	// 			{
	// 				HostFilePath:      filepath.Join(hasuraPath, "seeds"),
	// 				ContainerFilePath: "/seeds",
	// 				FileMode:          0o755,
	// 			},
	// 		},
	// 		Entrypoint: []string{"bash", "-c"},
	// 		Cmd:        []string{"touch config.yaml; hasura-cli metadata apply; hasura-cli migrate apply --all-databases; hasura-cli seed apply --all-databases; hasura-cli metadata reload;"},
	// 		WaitingFor: wait.ForExit(),
	// 		LifecycleHooks: []testcontainers.ContainerLifecycleHooks{
	// 			{
	// 				PostReadies: []testcontainers.ContainerHook{
	// 					func(ctx context.Context, container testcontainers.Container) error {
	// 						logger.Info("Applied Hasura migrations")
	// 						return nil
	// 					},
	// 				},
	// 			},
	// 		},
	// 	},
	// 	Started: true,
	// })
	// if err != nil {
	// 	return err
	// }

	// logger.Info("Terminating Hasura migration container...")
	// hasuraMigrationContainer.Terminate(ctx)
	// logger.Info("Hasura migration container terminated")

	viper.Set("api.port", 3080)

	logger.Info("Applying Hasura migrations")

	var hasuraConfig config.HasuraConfig
	err = viper.UnmarshalKey("hasura", &hasuraConfig)

	if err != nil {
		return err
	}

	test := hasura.NewHasuraService(&hasuraConfig)
	// Read json from file
	jsonFile, err := os.Open("hasura/meta.json")
	if err != nil {
		return err
	}
	defer jsonFile.Close()
	// Marshall json to hasura.ExportedMetadata
	var metadata hasura.ExportedMetadata
	jsonParser := json.NewDecoder(jsonFile)
	err = jsonParser.Decode(&metadata)

	if err != nil {
		return err
	}

	logger.Info("Loaded metadata json from file")

	migration_files, err := os.ReadDir("hasura/migrations/default")
	if err != nil {
		return err
	}

	if len(migration_files) > 0 {
		psqlInfo := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=disable", postgresIp, 5432, "postgres", creds.PostgresPassword, "postgres")
		db, err := sql.Open("postgres", psqlInfo)
		if err != nil {
			panic(err)
		}
		defer db.Close()
		for _, file := range migration_files {
			if file.IsDir() {
				_, err = os.Stat(fmt.Sprintf("hasura/migrations/default/%s/up.sql", file.Name()))
				if errors.Is(err, os.ErrNotExist) {
					err = os.RemoveAll(fmt.Sprintf("hasura/migrations/default/%s", file.Name()))
					if err != nil {
						return err
					}
					continue
				}
				logger.Info(fmt.Sprintf("Applying migration %s", file.Name()))
				query, err := os.ReadFile(fmt.Sprintf("hasura/migrations/default/%s/up.sql", file.Name()))
				if err != nil {
					panic(err)
				}
				_, err = db.Exec(string(query))
				if err != nil {
					return err
				}
			} else {
				return errors.New("invalid migration file")
			}
		}
		for _, source := range metadata.Sources {
			logger.Info(fmt.Sprintf("Tracking source %s", source.Name))
			test.AddDataSource(source.Name)
			sourceTables, err := test.GetSourceTables(source.Name)
			if err != nil {
				return err
			}

			var trackTables []hasura.TrackTable
			for _, table := range sourceTables {
				trackTables = append(trackTables, hasura.TrackTable{Name: table.Name})
			}
			test.TrackTables(source.Name, trackTables)
			relationships, err := test.GetSuggestedRelationships(source.Name)
			if err != nil {
				return err
			}
			for _, relationship := range relationships {
				test.AddRelationship(relationship, source.Name)
			}
		}
		logger.Info("Migration applied successfully, applying seeds")

		seed_files, err := os.ReadDir("hasura/seeds/default")
		if err != nil {
			return err
		}
		for _, file := range seed_files {
			query, err := os.ReadFile(fmt.Sprintf("hasura/seeds/default/%s", file.Name()))
			if err != nil {
				panic(err)
			}
			_, err = db.Exec(string(query))
			if err != nil {
				return err
			}
		}

		_, err = os.Stat("hasura/temporary_seeds/default")
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		if err == nil {
			seed_files, err := os.ReadDir("hasura/temporary_seeds/default")
			if err != nil {
				return err
			}
			for _, file := range seed_files {
				query, err := os.ReadFile(fmt.Sprintf("hasura/temporary_seeds/default/%s", file.Name()))
				if err != nil {
					panic(err)
				}
				_, err = db.Exec(string(query))
				if err != nil {
					return err
				}
			}
		}
	}

	logger.Info("Hasura migrations and seeds applied")

	logger.Info("Starting migration for Minio buckets")
	conf := &config.Config{}
	err = viper.Unmarshal(conf)
	if err != nil {
		return err
	}
	clients, err := client.NewClient(conf, logger)

	if err != nil {
		return err
	}
	err = minio.Migrate(clients.MinioClient)
	if err != nil {
		return err
	}

	logger.Info("Minio buckets migrated successfully")

	logger.Info("Starting OAuth2 setup")
	err = godotenv.Load()
	if err != nil {
		logger.Error(".env file not found, expecting .env file for storing credentials")
		return err
	}
	viper.Set("oauth.client_id", os.Getenv("OAUTH_CLIENT_ID"))
	viper.Set("oauth.client_secret", os.Getenv("OAUTH_CLIENT_SECRET"))
	viper.Set("oauth.tenant_id", os.Getenv("OAUTH_TENANT_ID"))
	viper.Set("oauth.redirect_url", "http://localhost:3080/v1/auth/callback")
	viper.Set("oauth.scopes", []string{"User.Read"})

	logger.Info("OAuth2 setup completed")

	logger.Info("Starting AI setup")
	viper.Set("ai.api_key", os.Getenv("OPENROUTER_API_KEY"))
	// viper.Set("ai.base_url", "https://openrouter.ai/api/v1/")

	logger.Info("AI setup completed")

	logger.Info("Starting Grader setup")
	viper.Set("grader.num_workers", os.Getenv("GRADER_NUM_WORKERS"))
	logger.Info("Grader config setup successfully")

	err = config.SaveConfigFromViper(logger)
	if err != nil {
		return err
	}

	<-ctx.Done()

	logger.Info("Termination signal received")
	fmt.Println("Do you want to save the current state of the database? (y/n)")
	fmt.Println("WARNING: Only latest migration will be kept!")
	input, err := bufio.NewReader(os.Stdin).ReadString('\n')
	if err != nil {
		return err
	}

	if input[0] == 'y' || input[0] == 'Y' {
		logger.Info("Exporting metadata")
		exported_metadata, err := test.ExportMetadata()
		if err != nil {
			return err
		}
		file, err := os.Create("hasura/meta.json")
		if err != nil {
			return err
		}
		defer file.Close()
		encoder := json.NewEncoder(file)
		encoder.SetIndent("", "  ")
		err = encoder.Encode(*exported_metadata)
		if err != nil {
			return err
		}
		migrationViper := viper.New()
		migrationViper.Set("version", 3)
		migrationViper.Set("endpoint", viper.GetString("hasura.endpoint"))
		migrationViper.Set("admin_secret", viper.GetString("hasura.admin_secret"))
		migrationViper.Set("metadata_directory", "metadata")
		migrationViper.Set("actions.kind", "synchronous")
		migrationViper.Set("actions.handler_webhook_baseurl", "http://localhost:3000")

		migrationViper.WriteConfigAs("./hasura/config.yaml")

		logger.Info("Creating hasura migration")

		command := exec.Command("hasura", "migrate", "create", "init", "--from-server", "--database-name", "default")
		command.Dir = "hasura"
		err = command.Run()
		if err != nil {
			return err
		}

		logger.Info("Clearing old hasura migrations")

		migration_files, err := os.ReadDir("hasura/migrations/default")
		if err != nil {
			return err
		}
		for i, file := range migration_files {
			if i < len(migration_files)-1 {
				err = os.RemoveAll(fmt.Sprintf("hasura/migrations/default/%s", file.Name()))
				if err != nil {
					return err
				}
			}
		}

		logger.Info("Exporting schema")

		command = exec.Command(
			"bash", "-c",
			fmt.Sprintf("gq %s/v1/graphql -H 'X-Hasura-Admin-Secret: %s' --introspect > schema.graphql", viper.GetString("hasura.endpoint"), viper.GetString("hasura.admin_secret")),
		)
		command.Dir = "internal/genqlient"
		err = command.Run()
		if err != nil {
			return err
		}
	}

	logger.Info("Shutting down the stack")
	for key, container := range stack {
		logger.Info("Stopping and removing container", slog.String("container", container.GetContainerID()), slog.Any("name", key))
		container.Terminate(ctx)
	}
	return ctx.Err()
}
