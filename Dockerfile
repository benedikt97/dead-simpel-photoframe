FROM alpine:latest

COPY photoframe /

EXPOSE 8080

CMD ["/photoframe"]