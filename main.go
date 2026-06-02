package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"time"
)

func main() {

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {

		w.Header().Set("Content-Type", "text/html; charset=utf-8")

		dataAtualizacao := time.Now().Format("02/01/2006 15:04:05")

		html := fmt.Sprintf(`
<!DOCTYPE html>
<html lang="pt-BR">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">

<title>Integrator Go Demo</title>

<style>

*{
	margin:0;
	padding:0;
	box-sizing:border-box;
}

body{
	font-family:Arial,Helvetica,sans-serif;
	background:
	radial-gradient(circle at top,#1d2f67,#020817);
	min-height:100vh;
	display:flex;
	align-items:center;
	justify-content:center;
	color:#fff;
	padding:30px;
}

.card{
	width:100%%;
	max-width:900px;
	background:rgba(255,255,255,.08);
	backdrop-filter:blur(12px);
	border:1px solid rgba(255,255,255,.12);
	border-radius:24px;
	padding:40px;
	box-shadow:0 20px 60px rgba(0,0,0,.4);
}

.badge{
	display:inline-block;
	background:rgba(249,67,104,.25);
	color:#ffb3c2;
	padding:8px 16px;
	border-radius:999px;
	font-size:13px;
	font-weight:bold;
	margin-bottom:20px;
}

h1{
	font-size:64px;
	line-height:1.05;
	margin-bottom:20px;
	font-weight:800;
}

p{
	color:#d9dceb;
	font-size:18px;
	line-height:1.7;
	margin-bottom:30px;
}

.grid{
	display:grid;
	grid-template-columns:repeat(4,1fr);
	gap:15px;
	margin-bottom:30px;
}

.info{
	background:rgba(255,255,255,.06);
	border:1px solid rgba(255,255,255,.1);
	border-radius:14px;
	padding:18px;
}

.info strong{
	display:block;
	margin-bottom:6px;
	font-size:14px;
}

.info span{
	color:#d4d7e5;
	font-size:13px;
}

.btn{
	display:inline-block;
	padding:15px 25px;
	border-radius:12px;
	background:linear-gradient(90deg,#ff5b87,#8d4cff);
	color:white;
	text-decoration:none;
	font-weight:bold;
}

.btn:hover{
	opacity:.9;
}

@media(max-width:768px){

	h1{
		font-size:42px;
	}

	.grid{
		grid-template-columns:1fr;
	}
}

</style>
</head>

<body>

<div class="card">

	<div class="badge">
		Deploy via Git no Painel ICP
	</div>

	<h1>
		Aplicativo Go<br>
		publicado com sucesso 🚀
	</h1>

	<p>
		Este é um projeto simples criado para demonstrar,
		em vídeo, como enviar um aplicativo Go para o GitHub
		e realizar o deploy automático através do Painel ICP.
	</p>

	<div class="grid">

		<div class="info">
			<strong>Linguagem</strong>
			<span>Go</span>
		</div>

		<div class="info">
			<strong>Versão</strong>
			<span>1.22</span>
		</div>

		<div class="info">
			<strong>Ambiente</strong>
			<span>production</span>
		</div>

		<div class="info">
			<strong>Atualizado em</strong>
			<span>%s</span>
		</div>

	</div>

	<a href="/status" class="btn">
		Integrator Host - PAINEL ICP!
	</a>

</div>

</body>
</html>
`, dataAtualizacao)

		fmt.Fprint(w, html)
	})

	http.HandleFunc("/status", func(w http.ResponseWriter, r *http.Request) {

		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		fmt.Fprintln(w, "Aplicação Go online")

	})

	log.Printf("Servidor iniciado na porta %s\n", port)

	err := http.ListenAndServe(":"+port, nil)
	if err != nil {
		log.Fatal(err)
	}
}
