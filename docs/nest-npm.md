# NestJS + npm:Dockerfileの比較(Better / Bad)

[nest-npm](../nest-npm/) のアプリを2種類のDockerfileでビルドし、サイズ、速度、安全性を比べた結果です。

- **Better**:[Dockerfile](../nest-npm/Dockerfile) の `prod` ステージ
- **Bad**:[Dockerfile.bad](../nest-npm/Dockerfile.bad)

## 結論

- **サイズと脆弱性は、Betterが大きく改善した。** サイズは484MBから83.9MB(約6分の1)、HIGH以上の脆弱性は444件から35件に減った。
- **実行ユーザーを `node` にすると、アプリの改ざんを防げた。** Badはrootで動いていた。
- **再ビルドは、Badの方が速かった。** アプリが小さく、Betterは `npm prune` などの手間の方が大きいため。
- **Betterでも `/tmp` には書き込めた。** 防ぐには、起動時に `--read-only` を付ける必要がある。

## 評価指標ごとの比較

| 評価指標 | Badの作り | Betterの作り | Badの結果 | Betterの結果 |
| --- | --- | --- | --- | --- |
| 再現性 | `node:latest` と `npm install` | Nodeのメジャー版を固定し、`npm ci` を使う | Node 26.15.1 | Node 24.24.0 |
| 再ビルド時間 | 最初に `COPY . .` | 依存の定義を先にコピーする | 7.7秒 | 11.0秒 |
| イメージサイズ | 1ステージで全部入れる | ステージを分け、`slim` を使う | 484MB | 83.9MB |
| 不要物の少なさ | 開発用の依存も残す | 本番用の依存だけ入れる | `/app` にソース、テスト、設定ファイルが残る | `/app` は `dist`、`node_modules`、`package.json` だけ |
| 実行ユーザー | 指定なし | `USER node` | `uid=0(root)` | `uid=1000(node)` |
| 停止時間 | `CMD ["npm", "run", ...]` | `node` を直接起動する | 0.718秒 | 0.151秒 |
| 脆弱性:OS | `node:latest` | `node:24-slim` | 413件(HIGH 406、CRITICAL 7) | 12件(HIGH 11、CRITICAL 1) |
| 脆弱性:Node.jsの依存 | 開発用の依存を含む | 本番用の依存だけ | 31件(HIGH 31、CRITICAL 0) | 23件(HIGH 23、CRITICAL 0) |

### 補足

- **再現性**:Badは `latest` を指定しているため、意図せずNode 26に上がっていた。
- **再ビルド時間**:Betterは、依存のインストール(`npm ci`)がキャッシュで0秒になる一方、`npm prune` に6.7秒かかった。依存のインストールが重い規模になるほど、Betterが有利になると考えられる。
- **イメージサイズ**:Badのベースイメージには、gccやgitなども含まれている。
- **脆弱性**:軽いベースイメージを使い、不要なものを入れないことが効いている。Betterに残る依存の23件は、ロックファイルを更新して再ビルドすると減る可能性がある。

## 攻撃者の立場での確認

アプリの穴を突かれ、コンテナの中でコマンドを実行された場面を想定しています。自分のPCのコンテナだけを対象にしました。

| 攻撃者がすること | 確認方法 | Badの結果 | Betterの結果 |
| --- | --- | --- | --- |
| 権限を調べる | `id` | ❌ root | ✅ node |
| アプリを改ざんする | `touch /app/dist/x` | 未計測 | ✅ `Permission denied` |
| `.env` を探す | `ls -a /app` | ✅ `.env` はない(ソースや設定ファイルは見える) | ✅ `.env` はない |
| イメージの履歴から盗む | `docker history --no-trunc` | ✅ 秘密情報は出ない | ✅ 秘密情報は出ない |
| 道具を探す | `which curl git gcc npm` | 未計測 | 未計測 |
| 不正ファイルを置く | `touch /tmp/x` | ❌ rootで書き込めた | ❌ nodeで書き込めた |
| 巨大なデータを送る | 約1.2MBのJSONをPOSTする | 未計測 | ✅ 413で拒否 |

✅ 防げた / ❌ 防げなかった

### 補足

- **秘密情報**:今回は、BadとBetterで差が出なかった。[.dockerignore](../nest-npm/.dockerignore) が両方のビルドに効いて `.env` を除外し、どちらのDockerfileも `ENV` に秘密情報を書いていないため。
- **巨大なデータ**:防いでいるのはDockerfileではなく、[main.ts](../nest-npm/src/main.ts) の `express.json({ limit: '1mb' })`。同じソースからビルドすれば、Badでも拒否されるはず。

## まだ計測していないこと

- 上の表で「未計測」とした項目
- [Dockerfile.bad.multi](../nest-npm/Dockerfile.bad.multi)(マルチステージだが、開発用の依存を残す版)の結果
- 起動時の設定による防御

| 起動時の設定 | 防げること |
| --- | --- |
| `--read-only` | ファイルの書き込み |
| `--cap-drop ALL` | 特別な権限の悪用 |
| `--security-opt no-new-privileges` | 権限の昇格 |
| `--memory`、`--pids-limit` | リソースの使い切り |

## 再現手順

[Makefile](../nest-npm/Makefile) のコマンドを、`nest-npm` ディレクトリで実行します。脆弱性の確認には [Trivy](https://trivy.dev/) が必要です。`node:latest` の中身や脆弱性の情報は日々変わるため、数値は計測した時期によって変わります。

```bash
# 1. ビルドしてサイズを比べる(キャッシュなし)
make build-prod build-prod_bad
make images

# 2. ソースを少し変えてから、再ビルド時間を比べる
time make rebuild-prod
time make rebuild-prod_bad

# 3. 起動する(それぞれ別のターミナルで)
make run-prod       # localhost:5001
make run-prod-bad   # localhost:5002

# 4. 攻撃者の立場で確認する(Badは末尾に -bad を付ける)
make id
make temper
make secret
make history
make tmpwrite
make flood          # Betterのみ

# 5. 停止時間を比べる
time docker stop nest-npm-prod-better
time docker stop nest-npm-prod-bad

# 6. 脆弱性を比べる
make trivy
make trivy-bad
```
