FROM alpine:latest
WORKDIR /home
COPY . .
ENV DUBBO_GO_CONFIG_PATH=config/dubbo.yaml
ENTRYPOINT ["./saas-dd-business"]
