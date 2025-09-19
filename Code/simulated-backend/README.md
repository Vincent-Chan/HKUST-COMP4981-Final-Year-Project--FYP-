This is a a [go](https://go.dev) repository for PAiCE with simulation docker containers.

# Getting Started

1. Install [Go](https://go.dev).
2. Install Docker.
3. Install [Hasura CLI](https://hasura.io/docs/2.0/hasura-cli/install-hasura-cli/).
4. Install [Graphqurl](https://github.com/hasura/graphqurl)
5. Run `make simulate` to start the services.
6. Access whatever you need to access as listed in `/config.yml`. All endpoints and credentials are listed there. You can access the endpoints as soon as you see the `config.yml` file. (Not the `/hasura/config.yaml` file)
7. Open another terminal windows and run `make serve` to start the http server.
8. Connect to the server using browser or curl or any other tools such as httpie or xh.
9. Send a SIGINT (ctrl+c) to the shell running `make simulate` or `make serve` to stop the services.
10. If you want to save the database, enter "y" when prompted.

# Notes
- If you want to save data, you can save the sql files as `/hasura/temporary_seeds/default/{timestamp}_{name}.sql`. You may refer to the sql code in `/hasura/seeds/default/` to see how the data is saved.

- If you want to use some function that is related to grader, make a directory `jar` in the root path of the repo, and put `zinc-grader-standalone.jar` inside (the naming should be correct).

# Generate template seeds
The following is to generate the template data for adding into the database for testing purpose.

### Step 1
Navigate to the folder `/hasura/template_seeds`.

### Step 2
Create a virtual environment and execute 
```
pip install -r requirements.txt
```

### Step 3
Execute 
```
python sql_generator.py
```
The generated sql files are stored in `./seeds/`.

### Step 4
Copy all the sql file to `../temporary_seeds/default` if you want to add these data into the database.

### Note
If you want more customizations, e.g. modifying the data inside the database, please check the README.md in `/hasura/template_seeds`.