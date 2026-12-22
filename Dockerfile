FROM golang:1.25.2

EXPOSE 9005
EXPOSE 9006

WORKDIR /app
COPY . /app

RUN go build .

CMD ["./mtd"]