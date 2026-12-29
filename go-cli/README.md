A go project to get a basic up and running website.
# `go run main.go --setup --sql --server --delete`
- Will setup the directories and files, with sql, put basic scaffolding for a website into them, run the server, then on CTRL-C gracefully close the server and delete project.
- These flags are independent of each other, and when no flags are given, nothing happens.
## SQL
- `--sql` is only necessary when wanting a basic database. The structure of the database is determined in the sql section of `main.go `.
- `sqlCreateExampleTable`, and then updated with `sqlInsertExample` 

# `sudo go run main.go --nginx`
- The `--nginx` flag must be ran in sudo. the flag update `/etc/nginx/conf.d`

#  sudo go run main.go --deploy`
- Deploy the server to:
    - `/opt/PROJECT_NAME`
    - `/var/lib/PROJECT_NAME` for the sql
    - `/etc/systemd/system/PROJECT_NAME`
    - And Create a non sudo user named: `PROJECT_NAME`

# `sudo go run main.go --update`
- With explicit args:
    - `--update opt`
    - `--update var`: included but does not overwrite the sql db that is in `/var/lib/PROJECT_NAME`
    - `--update systemd`
    - `--update nginx`
    - `--update all`: updates all of those directories

