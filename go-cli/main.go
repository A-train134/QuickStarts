// --- Layout ---
// SETUP - GLOBALS
// SQL
// META HEAD
// HANDLERS
// SYSTEMCTL
// RUN COMMAND GENERAL
// NGINX
// TYPES - STRUCTS
// HELPERS
// MAIN
// DATA
// --------------

// TODO
// Generate the data for the service and the confs
// for /var/lib/PROJECT_NAME/ have a deploy that changes where the sql is at
// the sql internals are not set up properly, sql for local and sql for deployed
package main

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"flag"
	"fmt"
	"html/template"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path"
	"path/filepath"
	"syscall"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

// SETUP - GLOBALS
var PROJECT_NAME = "test_site"
var DIR_NAME = PROJECT_NAME
var INDEX_HTML = "index.html"
var INDEX_CSS = "index.css"
var INDEX_JS = "index.js"
var STATIC = "static"
var IMAGES = "images"

var SQL = "sql"
var DB = "app.db"

var SYSD_SERVICE = PROJECT_NAME + ".service"
var SYSD_DIR = "/etc/systemd/system/"
var NGINX_CLIENT_CONF = PROJECT_NAME + "_client" + ".conf"
var NGINX_HOST_CONF = PROJECT_NAME + "_host" + ".conf"
var VAR_LIB = "/var/lib/"
var VAR_LIB_DIR = VAR_LIB + PROJECT_NAME
var OPT_LIB_DIR = "/opt/" + PROJECT_NAME

// favicon
// robots.txt
// sitemap.xml

var setup_sql = false

// Part of Setup
type Thing struct {
	Name  string
	Path  string
	IsDir bool
	Data  string
}

var project = Thing{Name: PROJECT_NAME, Path: PROJECT_NAME, IsDir: true, Data: ""}
var index = Thing{Name: INDEX_HTML, Path: PROJECT_NAME + "/" + INDEX_HTML, IsDir: false, Data: INDEX_DATA}
var static = Thing{Name: IMAGES, Path: PROJECT_NAME + "/" + STATIC, IsDir: true, Data: ""}
var css = Thing{Name: INDEX_CSS, Path: PROJECT_NAME + "/" + STATIC + "/" + INDEX_CSS, IsDir: false, Data: INDEX_CSS_DATA}
var js = Thing{Name: INDEX_CSS, Path: PROJECT_NAME + "/" + STATIC + "/" + INDEX_JS, IsDir: false, Data: INDEX_JS_DATA}
var images = Thing{Name: IMAGES, Path: PROJECT_NAME + "/" + STATIC + "/" + IMAGES, IsDir: true, Data: ""}

var sqlite = Thing{Name: SQL, Path: SQL, IsDir: true, Data: ""}
var database = Thing{Name: DB, Path: SQL + "/" + DB, IsDir: false, Data: ""}

var service = Thing{Name: SYSD_SERVICE, Path: SYSD_SERVICE, IsDir: false, Data: SYSD_SERVICE_DATA}
var nginx_client = Thing{Name: NGINX_CLIENT_CONF, Path: NGINX_CLIENT_CONF, IsDir: false, Data: NGINX_CLIENT_CONF_DATA}
var nginx_host = Thing{Name: NGINX_HOST_CONF, Path: NGINX_HOST_CONF, IsDir: false, Data: NGINX_HOST_CONF_DATA}

var things = []Thing{project, static, images, index, css, js, sqlite, database, service, nginx_client, nginx_host}

func setup() {
	for i := range len(things) {
		// info, err := os.Stat(things[i].Name)
		_, err := os.Stat(things[i].Path)
		if err != nil { // what
			log.Println(err)
			if things[i].IsDir {
				log.Println("Create ", things[i].Name)
				os.Mkdir(things[i].Path, 0755)
			} else if !(things[i].IsDir) {
				log.Println("Create ", things[i].Name)
				file, err := os.Create(things[i].Path)
				if err != nil {
					panic(err)
				} else {
					log.Println(file.Name())
				}
				defer file.Close()
				// SQL file setup
				if things[i].Name == DB && setup_sql {
					log.Println("Sql Database")
				} else {
					n, err := file.WriteString(things[i].Data)
					if err != nil {
						log.Println(things[i].Name, "write error")
						panic(err)
					} else {
						log.Println("wrote", things[i].Name, n)
					}
				}
				//
			}
			// SQL file setup
			if things[i].Name == DB && setup_sql {
				log.Println("Create db table")
				db, err := sql.Open("sqlite3", things[i].Path)
				if err != nil {
					log.Fatal(err)
				}
				defer db.Close()
				if err := db.Ping(); err != nil {
					log.Fatal(err)
				}
				sqlCreateExampleTable(db)
				sqlInsertExample(db, "example")
				continue
			}
		}
	}
}

// SQL
func sqlCreateExampleTable(db *sql.DB) {
	exec := `
	create table if not exists example(
		id integer primary key autoincrement,
		name text not null);
	`
	a, err := db.Exec(exec)
	if err != nil {
		log.Fatal(err)
	}
	_ = a
}
func sqlInsertExample(db *sql.DB, Name string) {
	exec := `insert into example(name) VALUES(?)`
	a, err := db.Exec(exec, Name)
	if err != nil {
		log.Fatal(err)
	}
	_ = a

}

// META HEAD
var META_HTML = template.HTML(fmt.Sprintf(`<meta name="viewport" content="width=device-width initial-scale=1.0">`))
var FAVICON_HTML = template.HTML(fmt.Sprintf(`<link rel="icon" href="%s/%s/favicon.ico" type="image/x-icon">`, STATIC, IMAGES))

type HEAD_HTML struct {
	Meta    template.HTML
	Favicon template.HTML
}

// HANDLERS
func indexHandler(w http.ResponseWriter, r *http.Request) {
	templ := template.Must(template.ParseFiles("./" + PROJECT_NAME + "/" + INDEX_HTML))
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return

	}
	head := HEAD_HTML{Meta: META_HTML, Favicon: FAVICON_HTML}
	err := templ.Execute(w, struct{ T HEAD_HTML }{head})
	if err != nil {
		log.Println(err)
	}
}

// SYSTEMCTL
func runSystemctlCommand(args ...string) error {
	cmd := exec.Command("systemctl", args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	output := stdout.String() + stderr.String()

	if err != nil {
		return fmt.Errorf("systemctl %v failed: %v\n%s", args, err, output)
	}
	if output != "" {
		log.Print(output)
	}

	return nil
}

// These might be unnecessary
func systemctlStop(arg string) error {
	return runSystemctlCommand("stop", arg)
}
func systemctlStatus(arg string) error {
	return runSystemctlCommand("status", arg)
}
func systemctlStart(arg string) error {
	return runSystemctlCommand("start", arg)
}
func systemctlEnable(arg string) error {
	return runSystemctlCommand("enable", arg)
}
func systemctlDaemonReload() error {
	return runSystemctlCommand("daemon-reload")
}
func systemctlRestart(arg string) error {
	return runSystemctlCommand("restart", arg)
}

// RUN COMMAND GENERAL
func runCommand(command string, args ...string) error {
	cmd := exec.Command(command, args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	output := stdout.String() + stderr.String()

	if err != nil {
		return fmt.Errorf("%s %v failed: %v\n%s", command, args, err, output)
	}
	if output != "" {
		log.Print(output)
	}
	return nil
}

// NGINX
func runNginxCommand(args ...string) error {
	cmd := exec.Command("nginx", args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	output := stdout.String() + stderr.String()

	if err != nil {
		return fmt.Errorf("nginx %v failed: %v\n%s", args, err, output)
	}
	if output != "" {
		log.Print(output)
	}
	return nil
}
func nginxTest() error {
	return runNginxCommand("-t")
}
func nginxReload() error {
	return runNginxCommand("-s", "reload")
}

// dest_dir := "/etc/nginx/conf.d/"
// src := "basic_site.conf"
func archNginxSetup(dest_dir string, src string) error {
	log.Println("Testing and Reloading nginx on Omarchy")
	err := copyFile(src, dest_dir)
	if err != nil {
		fmt.Println(err)
		return err
	}
	//
	err = nginxTest()
	if err != nil {
		fmt.Println("Config Test Failed", err)
		return err
	}
	//
	err = nginxReload()
	if err != nil {
		fmt.Println("Reload Test Failed", err)
		return err
	}
	fmt.Println("Nginx tested and reloaded successfully")
	return err
}

// TYPES - STRUCTS

// HELPERS
func isRoot() bool {
	return os.Geteuid() == 0
}

func recoverMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				log.Printf("panic serving %s: %v", r.URL.Path, rec)
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// src and dest are backwards for go
func copyFile(src string, dst string) error {
	log.Printf("Copying %s to %s", src, dst)
	var pathErr *os.PathError
	err := os.Mkdir(dst, 0755)
	if errors.As(err, &pathErr) {
		if errors.Is(pathErr.Err, os.ErrExist) {
			log.Printf("%s exists\nopen %s\n", dst, src)
			src_file, err := os.Open(src)
			if err != nil {
				log.Println(err)
				return err
			}
			defer src_file.Close()
			dst_path := path.Join(dst, filepath.Base(src)) // create destination path
			dest_file, err := os.Create(dst_path)          // create destination file
			if err != nil {
				log.Println(err)
				return err
			}
			defer dest_file.Close()
			_, err = io.Copy(dest_file, src_file) // copy to destination from source
			return err
		}
		return err
	}
	return err
}

// MAIN
func main() {
	log.Println("Hello")
	//
	if isRoot() {
		log.Println("Running as Root")
	}
	//
	setup_flag := flag.Bool("setup", false, "Runs Dir and file setup")
	server_flag := flag.Bool("server", false, "Runs the server")
	delete_flag := flag.Bool("delete", false, "deletes the dir and files, Sudo to clean up opt, var, nginx, systemd, and user")
	nginx_flag := flag.Bool("nginx", false, "nginx on arch/omarchy using conf.d")
	sql_flag := flag.Bool("sql", false, "setup sql DB")
	deploy_flag := flag.Bool("deploy", false, "Copy the server files for /opt, /var/lib/, /etc/nginx/conf.d, /etc/systemd/system/ and create a non sudo user to run the server")
	update_flag := flag.Bool("update", false, "Update the existing files and directories")
	//
	test_copy_flag := flag.Bool("test", false, "test the copy")
	//
	flag.Parse()
	//
	if *update_flag {
		if !isRoot() {
			log.Println("Requires Sudo")
			return
		}
		log.Println("Update the existing the directories")
		systemctlStop(SYSD_SERVICE)
		args := flag.Args()
		if len(args) == 0 {
			log.Println("No args")
			log.Printf("opt\nvar\nnginx\nsystemd\nnginx\nall")
			return
		}
		if args[0] == "all" {
			args = []string{"opt", "var", "systemd", "nginx"}
		}
		for _, arg := range args {
			switch arg {
			case "opt":
				log.Println("Update opt")
				// os.RemoveAll("/opt/" + PROJECT_NAME)
				os.RemoveAll(OPT_LIB_DIR)
				//
				err := os.CopyFS(OPT_LIB_DIR+"/"+PROJECT_NAME, os.DirFS("./"+PROJECT_NAME))
				if err != nil {
					log.Println(err)
					return
				}
				log.Println("Copy Go server to ", OPT_LIB_DIR)
				err = copyFile("./server", OPT_LIB_DIR)
				if err != nil {
					log.Println(err)
					return
				}
				err = runCommand("chown", PROJECT_NAME+":"+PROJECT_NAME, OPT_LIB_DIR)
				if err != nil {
					log.Println(err)
				}
				err = runCommand("chmod", "755", OPT_LIB_DIR)
				if err != nil {
					log.Println(err)
				}
				//
				err = runCommand("chmod", "755", OPT_LIB_DIR+"/server")
				if err != nil {
					log.Println(err)
				}
			case "var":
				log.Println("No Update to the var SQL DB")
				log.Println("Don't want to overwrite the data")
				// log.Println("Update ", VAR_LIB)
				// os.RemoveAll(VAR_LIB + PROJECT_NAME)
				// err := os.CopyFS(VAR_LIB_DIR+"/sql", os.DirFS(SQL))
				// if err != nil {
				// 	log.Println(err)
				// 	return
				// }
				// err = runCommand("chown", PROJECT_NAME+":"+PROJECT_NAME, VAR_LIB_DIR)
				// if err != nil {
				// 	log.Println(err)
				// }
				// err = runCommand("chmod", "750", VAR_LIB_DIR)
				// if err != nil {
				// 	log.Println(err)
				// }
			case "systemd":
				log.Println("Update systemd")
				os.Remove(SYSD_DIR + "/" + SYSD_SERVICE)
				err := copyFile(SYSD_SERVICE, SYSD_DIR)
				if err != nil {
					log.Println(err)
					return
				}
			case "nginx":
				log.Println("Update nginx")
				os.Remove("/etc/nginx/conf.d/" + NGINX_CLIENT_CONF)
				err := archNginxSetup("/etc/nginx/conf.d/", "./"+NGINX_CLIENT_CONF)
				if err != nil {
					log.Println("nginx error: ", err)
					return
				}
				err = nginxTest()
				if err != nil {
					fmt.Println("Config Test Failed", err)
					return
				}
				//
				err = nginxReload()
				if err != nil {
					fmt.Println("Reload Test Failed", err)
					return
				}
			default:
				log.Println("No update")
				return
			}
		}
		systemctlDaemonReload()
		systemctlStart(SYSD_SERVICE)
		return
	}
	if *deploy_flag {
		log.Println("opt flag\nCopy directory")
		// /opt/name/name/ so server can live next the the FS
		err := os.CopyFS(OPT_LIB_DIR+"/"+PROJECT_NAME, os.DirFS("./"+PROJECT_NAME))
		if err != nil {
			log.Println(err)
			return
		}
		log.Println("Copy Go server to ", OPT_LIB_DIR)
		err = copyFile("./server", OPT_LIB_DIR)
		if err != nil {
			log.Println(err)
			return
		}
		// /var/lib/
		err = os.CopyFS(VAR_LIB_DIR+"/sql", os.DirFS(SQL))
		if err != nil {
			log.Println(err)
			return
		}
		//

		log.Println("Copy systemd service")
		err = copyFile(SYSD_SERVICE, SYSD_DIR)
		if err != nil {
			log.Println(err)
			return
		}
		// user stuff
		err = runCommand("useradd", "--system", "--no-create-home", "--shell", "/usr/sbin/nologin", PROJECT_NAME)
		if err != nil {
			log.Println(err)
		}
		// handle opt
		err = runCommand("chown", PROJECT_NAME+":"+PROJECT_NAME, OPT_LIB_DIR)
		if err != nil {
			log.Println(err)
		}
		err = runCommand("chmod", "755", OPT_LIB_DIR)
		if err != nil {
			log.Println(err)
		}
		//
		err = runCommand("chmod", "755", OPT_LIB_DIR+"/server")
		if err != nil {
			log.Println(err)
		}
		// handle /var/lib/  SQL
		err = runCommand("chown", "-R", PROJECT_NAME+":"+PROJECT_NAME, VAR_LIB_DIR)
		if err != nil {
			log.Println(err)
		}
		err = runCommand("chmod", "750", VAR_LIB_DIR)
		if err != nil {
			log.Println(err)
		}
		systemctlDaemonReload()
		systemctlEnable(SYSD_SERVICE)
		systemctlStart(SYSD_SERVICE)

		return
	}
	if *test_copy_flag {
		args := flag.Args()
		if len(args) > 2 {
			log.Println("To many args")
			return
		}
		err := copyFile(args[0], args[1])
		if err != nil {
			log.Println(err)
			return
		}
	}
	if *nginx_flag {
		err := archNginxSetup("/etc/nginx/conf.d/", "./"+NGINX_CLIENT_CONF)
		if err != nil {
			log.Println("nginx error: ", err)
		}
		return
	}
	//
	setup_sql = *sql_flag
	//
	if *setup_flag {
		if isRoot() {
			log.Println("NO, Running as Root")
			return
		}
		setup()
	}
	// clean up /opt/PROJECT_NAME/
	// delete something that doesn't exist? NGINX_CONFS
	// NGINX_CONFS is either one or the other
	if *delete_flag {
		// THIS IS DANGEROUS (-_-;)
		if isRoot() {
			log.Println(" Sudo delete (-_-;)\n Handle opt, nginx/conf.d/ and Systemd service ")
			os.Remove("/etc/nginx/conf.d/" + NGINX_CLIENT_CONF)
			os.Remove("/etc/nginx/conf.d/" + NGINX_HOST_CONF)
			os.RemoveAll("/opt/" + PROJECT_NAME)
			systemctlStop(SYSD_SERVICE)
			os.RemoveAll(VAR_LIB_DIR)
			os.Remove(SYSD_DIR + "/" + SYSD_SERVICE)
			systemctlDaemonReload()
			runCommand("userdel", "-r", PROJECT_NAME)
			return
		}
		log.Println("Delete Project")
		os.RemoveAll("./" + PROJECT_NAME)
		os.RemoveAll("./" + SQL)
		os.Remove("./" + SYSD_SERVICE)
		os.Remove("./" + NGINX_CLIENT_CONF)
		os.Remove("./" + NGINX_HOST_CONF)
	}
	//
	if *server_flag {
		if isRoot() {
			log.Println("NO, Running as Root")
			return
		}
		var app_db *sql.DB = nil
		//
		if *sql_flag {
			log.Println("Using SQL")
			args := flag.Args()
			db_dir := ""
			switch {
			case len(args) == 0:
				log.Println("Using local SQL DB")
				db_dir = "./" + SQL + "/" + DB
			case len(args) > 1:
				log.Fatal("Too many args")
			case args[0] == "localsql":
				db_dir = "./" + SQL + "/" + DB
			case args[0] == "deploysql":
				log.Println("Using deploy SQL DB")
				db_dir = filepath.Join(VAR_LIB_DIR, SQL, DB)
			default:
				log.Fatalf("Bad args %q: use localql or deploysql", args[0])
			}
			//
			db, err := sql.Open("sqlite3", db_dir)
			if err != nil {
				log.Fatal(err)
			}
			err = db.Ping()
			if err != nil {
				log.Fatal(err)
			}
			app_db = db
		}
		srv := http.Server{Addr: ":9000", Handler: recoverMiddleware(http.DefaultServeMux)}
		http.HandleFunc("/", indexHandler)
		http.Handle("/"+STATIC+"/", http.StripPrefix("/"+STATIC+"/", http.FileServer(http.Dir("./"+PROJECT_NAME+"/"+STATIC))))
		log.Println("Server Starting 9000")
		//
		sig := make(chan os.Signal, 1)
		signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
		go func() {
			<-sig
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			//
			err := srv.Shutdown(ctx)
			if err != nil {
				log.Println("shutdown err ", err)
			}
		}()
		err := srv.ListenAndServe()
		if err != nil && err != http.ErrServerClosed {
			log.Fatalln("listen and serve fail")
		}
		//
		if app_db != nil {
			log.Println("Close sqlite3 DB")
			app_db.Close()
		}
		log.Println("Shutdown Server")
	}
}

// DATA
// do templates
var INDEX_DATA = fmt.Sprintf(`
<!DOCTYPE html>
<html>

<head>
    {{.T.Meta}}
    {{.T.Favicon}}
    <link rel="stylesheet" href="/%s/%s">
    <script src="%s/%s"></script>
</head>

<body>
    <div>The Center</div>
    <div>Basic Go Website</div>
</body>

</html>
`, STATIC, "index.css", STATIC, "index.js")

var INDEX_JS_DATA = `
document.addEventListener("DOMContentLoaded", () => {
    console.log("DOMContentLoaded")
})
`
var INDEX_CSS_DATA = `
html body{
	height: 100vh;
	margin: 0;
	overflow: hidden;

}
body {
	display: flex;
	justify-content: center;
	align-items: center;
	flex-direction: column;
	background-color: rgb(20,20,20);
	color: white;
	text-shadow: 0 0 3px black;

}
`
var SYSD_SERVICE_DATA = fmt.Sprintf(`
[Unit]
Description=%s Go Server
After=network.target

[Service]
ExecStart=/opt/%s/server --server --sql deploysql 
WorkingDirectory=/opt/%s
Restart=on-failure
RestartSec=2s
User=%s
Group=%s

# Security hardening
NoNewPrivileges=true
ProtectSystem=strict
ReadWritePaths=%s %s
ProtectHome=true
PrivateTmp=true

[Install]
WantedBy=multi-user.target

`, PROJECT_NAME, PROJECT_NAME, PROJECT_NAME, PROJECT_NAME, PROJECT_NAME, VAR_LIB_DIR, "/opt/"+PROJECT_NAME)

// needs some more variables
var NGINX_CLIENT_CONF_DATA = fmt.Sprintf(`
# vim :set filetype=nginx
server{
    # server_name 0.0.0.0;
    server_name localhost;
	location / {
		proxy_pass http://127.0.0.1:9000;
		proxy_http_version 1.1;
		proxy_set_header Upgrade $http_upgrade;
		proxy_set_header Connection "upgrade";
		proxy_read_timeout 120s;
		proxy_set_header Host $host;
		proxy_set_header X-Forwarded-Host $host;
		proxy_set_header X-Real-IP $remote_addr;
		proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
		proxy_set_header X-Forwarded-Proto $scheme;
	}
    listen 8889;
}
`)

// the url. maybe the ip through incus and go
var NGINX_HOST_CONF_DATA = fmt.Sprintf(`
server{
    # CHANGE EXAMPLE.COM
    server_name example.com;
    location / {
	# CHANGE CONTAINER IP
	proxy_pass http://{container_ip}:9000;
	proxy_http_version 1.1;
	proxy_set_header Upgrade $http_upgrade;
	proxy_set_header Connection "upgrade";
	proxy_read_timeout 120s;
	proxy_set_header Host $host;
	proxy_set_header X-Forwarded-Host $host;
	proxy_set_header X-Real-IP $remote_addr;
	proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
	proxy_set_header X-Forwarded-Proto $scheme;
    }
    listen 443 ssl;
}
server{
    listen 80;
    # CHANGE EXAMPLE.COM
    server_name example.com;
}
`)
