
REMOTE_PATH=/www/wwwroot/pro-searcher
REMOTE_SITE=root@123.56.26.90

build-frontend:
	npm install \
		&& npm run build --verbose
	cd dist \
		&& zip -r dist.zip .

deploy: build-frontend
	scp -r dist/dist.zip $(REMOTE_SITE):$(REMOTE_PATH)
	ssh $(REMOTE_SITE) "cd $(REMOTE_PATH) && unzip -o -d ./ dist.zip && rm -f dist.zip"