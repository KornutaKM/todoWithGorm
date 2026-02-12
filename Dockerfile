FROM golang:alpine

WORKDIR /app

COPY . .

RUN go mod tidy
RUN go build -0 /app/exe 

CMD [ "make", "exe" ]