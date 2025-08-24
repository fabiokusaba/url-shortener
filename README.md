# URL Shortener 📎

Projeto de estudos de um Encurtador de URLs desenvolvido em Golang, com suporte a redirecionamento rápido, cache em Redis e persistência em Postgres.

## ✨ Escopo do Projeto

- Criar URLs curtas a partir de uma URL original.
- Redirecionar para a URL original a partir do código encurtado.
- Persistir dados em Postgres.
- Utilizar Redis como cache para acelerar os redirecionamentos.
- Gerar códigos curtos utilizando conversão Base62.

## 🛠️ Tecnologias Utilizadas

- Golang (Echo Framework)
- PostgreSQL
- Redis
- Docker & Docker Compose
- Base62 Encoding