FROM gcr.io/distroless/base-debian12

WORKDIR /

COPY main main
COPY conf/app.conf conf/app.conf
# relaciones de los servicios, se leen al arrancar
COPY config config

ENTRYPOINT ["/main"]
