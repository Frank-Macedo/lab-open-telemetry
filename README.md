# Tracing Distribuído com OpenTelemetry + Zipkin (Golang)

Este projeto demonstra a implementação de **observabilidade com tracing distribuído** utilizando **OpenTelemetry**, **Zipkin** e uma arquitetura de **microserviços em Golang**.

O objetivo principal é instrumentar dois serviços para visualizar o fluxo completo de uma requisição, incluindo **spans manuais para chamadas externas**.

---

##  Arquitetura

O sistema é composto por:

* **Serviço A – CEP Validator**
* **Serviço B – Forecast (Clima)**
* **OpenTelemetry Collector**
* **Zipkin (visualização dos traces)**

Fluxo de tracing:

```
Cliente → Serviço A → Serviço B → APIs externas
```

APIs externas utilizadas:

* Busca de endereço (ViaCEP)
* Busca de clima

---

## Requisitos de Observabilidade Implementados

✔ Tracing distribuído entre os serviços
✔ Propagação de contexto
✔ Criação de spans manuais
✔ OTEL Collector como intermediário
✔ Visualização dos traces no Zipkin

Spans manuais foram criados para:

* Busca de CEP (API ViaCEP)
* Busca de temperatura (API externa de clima)

---

## Tecnologias Utilizadas

* Go
* OpenTelemetry
* Zipkin
* Docker
* Docker Compose


##  Como Executar o Projeto

### 1️ Clonar o repositório

```bash
git clone <url-do-repositorio>
cd Lab_OpenTelemetry
```

---

### 2️ Subir o ambiente

```bash
docker compose up --build
```

Isso irá iniciar:

* Serviço A (CEP Validator)
* Serviço B (Forecast)
* OTEL Collector
* Zipkin

---

## Como realizar a requisição no Serviço A

O Serviço A recebe uma requisição POST para validar o CEP e buscar a temperatura.

### Endpoint:

```
POST http://localhost:8081/validate
```

### Exemplo de Body:

```json
{
  "cep": "01001000"
}
```

---

## 🔍 Como visualizar os traces no Zipkin

Após subir o ambiente:

Acesse no navegador:

```
http://localhost:9411
```

Você poderá visualizar:

* O fluxo completo da requisição
* Tempo de resposta de cada serviço
* Spans automáticos e manuais
* Chamadas externas instrumentadas

Exemplo de fluxo:

```
Request → CEP Validator → Forecast → ViaCEP → Weather API
```

---

## Observações

Este projeto demonstra boas práticas de observabilidade:

* Separação de responsabilidades entre serviços
* Instrumentação com OpenTelemetry
* Uso de Collector para exportação
* Tracing distribuído com propagação de contexto
* Monitoramento de dependências externas

---

## 👨‍💻 Autor

Franklin Macedo
Desenvolvedor Backend | Golang | Observabilidade
