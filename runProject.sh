docker stop $(docker ps -aq)
docker-compose up --build -d
export PATH=$PATH:$HOME/go/bin
export PATH=$PATH:/usr/local/go/bin