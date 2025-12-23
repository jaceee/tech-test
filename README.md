# Instructions:

There are http files in the `http-request` folder showcasing the 3 requests, you can use the `REST Client` extension on VS Code or any other rest client that accepts HTTP file format.

You need to run the `docker-compose.yml` so the postgres service is set up, if you change the settings or want to run it using other database you will need to change the connection string (which for a full application should use a config package to read from environment) that's located in `pkg/db/db.go#L25`.

The program will automatically run the migrations in `pkg/db/migrations` if needed, which currently only has 1 migration creating the `events` table.
