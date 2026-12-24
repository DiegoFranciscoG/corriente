# Recolector de corriente: programa en Go y pdftotext (poppler-utils).
FROM golang:1.26-trixie AS compilar
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY db ./db
COPY datos ./datos
COPY recolector ./recolector
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /recolector ./recolector/cmd/recolector

FROM debian:trixie-slim
RUN apt-get update \
 && apt-get install -y --no-install-recommends poppler-utils ca-certificates tzdata \
 && rm -rf /var/lib/apt/lists/* \
 && useradd --uid 10001 --no-create-home --shell /usr/sbin/nologin corriente \
 && install -d -o 10001 /publicar
COPY --from=compilar /recolector /usr/local/bin/recolector
USER 10001
ENV TZ=America/Guayaquil
ENTRYPOINT ["recolector"]
CMD ["fuentes"]
