IMAGE_NAME := nest-npm-prod

images:
	docker images $(IMAGE_NAME)

build-prod:
	docker build --no-cache --target prod -t $(IMAGE_NAME):better -f ./Dockerfile .

build-prod_bad:
	docker build --no-cache -t $(IMAGE_NAME):bad -f ./Dockerfile.bad .

build-prod_bad_multi:
	docker build --no-cache --target prod -t $(IMAGE_NAME):bad_multi -f ./Dockerfile.bad.multi .

# 再ビルド キャッシュを使う。
rebuild-prod:
	docker build --target prod -t $(IMAGE_NAME):better -f ./Dockerfile .

rebuild-prod_bad:
	docker build -t $(IMAGE_NAME):bad -f ./Dockerfile.bad .

ps:
	docker ps | grep $(IMAGE_NAME)

run-prod:
	docker run --rm  --name $(IMAGE_NAME)-better -p 5001:3000 $(IMAGE_NAME):better

run-prod-bad:
	docker run --rm  --name $(IMAGE_NAME)-bad -p 5002:3000 $(IMAGE_NAME):bad

down:
	docker stop $(IMAGE_NAME)-better || true
	docker stop $(IMAGE_NAME)-bad || true

# 権限を調べる
id:
	docker exec $(IMAGE_NAME)-better id

id-bad:
	docker exec $(IMAGE_NAME)-bad id

# アプリを改ざんする
temper:
	docker exec $(IMAGE_NAME)-better touch /app/dist/x

temper-bad:
	docker exec $(IMAGE_NAME)-bad touch /app/dist/x

# 秘密情報を探す
secret:
	docker exec $(IMAGE_NAME)-better ls -a /app

secret-bad:
	docker exec $(IMAGE_NAME)-bad ls -a /app

# イメージから秘密情報を探す
history:
	docker history --no-trunc $(IMAGE_NAME):better

history-bad:
	docker history --no-trunc $(IMAGE_NAME):bad

# 不正ファイルを置く
tmpwrite:
	docker exec $(IMAGE_NAME)-better touch /tmp/x

tmpwrite-bad:
	docker exec $(IMAGE_NAME)-bad touch /tmp/x

# 巨大なデータを送る
flood:
	python3 -c 'print("{\"data\":\"" + "a"*1200000 + "\"}")' > /tmp/big.json
	curl -i -X POST localhost:5001 -H 'Content-Type: application/json' --data-binary @/tmp/big.json

# 脆弱性を調べる
trivy:
	trivy image --severity HIGH,CRITICAL $(IMAGE_NAME):better

trivy-bad:
	trivy image --severity HIGH,CRITICAL $(IMAGE_NAME):bad
