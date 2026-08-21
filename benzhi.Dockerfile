# Benzhi evaluation Dockerfile for task144-hypocenter.
# Pure-Go project with go.sum; the native HTML/CSS/JS frontend is embedded via
# //go:embed so no Node build is needed. Template A (Go + go.sum, no Node).
FROM golang:1.26.3

WORKDIR /app

# Go dependencies (cached layer).
COPY go.mod go.sum ./
RUN go mod download

COPY . .
# Pre-compile once; the compile cache stays in the image. Does not affect edits.
RUN go build ./...

# Container starts in a shell for evaluation.
CMD ["bash"]
