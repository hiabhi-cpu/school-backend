FROM golang:tip-alpine3.22

WORKDIR /app

COPY . .

RUN go build

EXPOSE 8080

CMD ["./school-backend"]