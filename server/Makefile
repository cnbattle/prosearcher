REMOTE_PATH=/www/wwwroot/pro-searcher-sever
REMOTE_SITE=root@123.56.26.90

# build server
build-server: clear
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o pro-searcher -mod vendor

clear:
	rm -rf pro-searcher*

deploy: build-server
	ssh $(REMOTE_SITE) "cd $(REMOTE_PATH); mkdir -p newbuilds;  mkdir -p oldbuilds;"
	scp admin.sh pro-searcher $(REMOTE_SITE):$(REMOTE_PATH)/newbuilds
	ssh $(REMOTE_SITE) "cd $(REMOTE_PATH) && cp newbuilds/admin.sh admin.sh && sh admin.sh stop"
	ssh $(REMOTE_SITE) "cd $(REMOTE_PATH) && cp pro-searcher oldbuilds/pro-searcher && cp newbuilds/pro-searcher pro-searcher && sh admin.sh restart"
