FROM debian:11

WORKDIR /opt/testmcp

COPY bin/card-service bin/academic-service bin/network-service bin/library-service /opt/testmcp/bin/
COPY configs /opt/testmcp/configs
COPY start.sh /opt/testmcp/start.sh

RUN chmod +x /opt/testmcp/start.sh /opt/testmcp/bin/*

# card: 8081/18081/28081, academic: 8082/18082/28082,
# network: 8083/18083/28083, library: 8084/18084/28084
EXPOSE 8081 8082 8083 8084 \
       18081 18082 18083 18084 \
       28081 28082 28083 28084

ENTRYPOINT ["/opt/testmcp/start.sh"]
