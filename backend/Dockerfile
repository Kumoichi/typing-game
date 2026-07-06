# Golang環境のAlpineを使うって意味。AlpineはLinux環境でここに共通で使うGo環境が用意される
FROM golang:alpine AS builder
# これはDockerのAlpine環境のAppディレクトリを指す
WORKDIR /app
# Go.modとGo.sumはライブラリが変わらない限りは内容が変更のないファイルである。なのでキャッシュとしてコピーをしておく
# ファイルに変更があるとハッシュ値が変更されて、そのハッシュ値の変更があったら再度COPYされる
COPY go.mod go.sum ./
# これはgo.modに書かれているライブラリをインターネットからダウンロードする
RUN go mod download
# 今いるディレクトリをWorkDIRに入れる。
# 今いるディレクトリはBackendディレクトリ、WORKDIRはAlpineのAppディレクトリ
COPY . .
# main.goをコンパイルしてバイナリファイルを作成する
# そのバイナリファイル名はserverとなる
RUN go build -o server ./main.go

FROM alpine:3.21
WORKDIR /app
# 上でつけているbuilderっていう名前のalpineのapp/serverの内容をいまの/appディレクトリに内容をコピーするってこと？
COPY --from=builder /app/server .
# これは８０８０を使うよっていう宣言。これはドキュメント的な役割で、書かなくても動くらしい
EXPOSE 8080
# ここでコピーをした./serverビルドファイルが実行される
CMD ["./server"]
