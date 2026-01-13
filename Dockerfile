FROM alpine:latest

COPY build/photoframe /usr/local/bin
COPY templates /templates

EXPOSE 8080

CMD ["photoframe"]