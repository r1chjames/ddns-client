docker stop ddns && docker rm ddns

docker pull registry.gitlab.com/r1chjames/ddns-client/ddns-client:master

docker run -d \
--name=ddns --restart=always \
-v /opt/docker/ddns/config:/config \
-p 8126:8126 \
registry.gitlab.com/r1chjames/ddns-client/ddns-client:master
