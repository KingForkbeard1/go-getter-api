\# Beginner’s Toolkit: Getting Started with Go (Golang)



\## 1. Title \& Objective

\*Technology:\* Go (Golang)

\*Objective:\* To set up the Go environment and create a REST API that runs both locally and in the cloud (Render).

\*Why this tech?\* I chose Go because it is a high-performance compiled language used by companies like Uber and Google for backend infrastructure.



\## 2. Quick Summary

\*What is it?\* Go is a statically typed, compiled programming language designed at Google. It is known for its simplicity and built-in concurrency.

\*Use Cases:\* Cloud services, microservices, and command-line tools.



\## 3. System Requirements

\* \*OS:\* Windows / Mac / Linux

\* \*Tools:\* VS Code, Git

\* \*Dependencies:\* Go 1.21+



\## 4. Installation \& Setup

1\.  \*Install Go:\* Download from \[go.dev/dl](https://go.dev/dl/).

2\.  \*Verify:\* Run go version in terminal.

3\.  \*Initialize Module:\* Run go mod init go-getter-api.



\## 5. Minimal Working Example

The main.go file creates a web server. It uses os.Getenv("PORT") to ensure it works on cloud platforms where ports are assigned dynamically.



\*To Run Locally:\*

```bash

go run .

