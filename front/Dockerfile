FROM node:20-alpine
WORKDIR /app
# キャッシュ最適なのためにpackage.jsonをコピーしている
COPY package*.json ./
# もしPackageJSONのファイル内容が変わっていなければNPM installは実行されない
RUN npm install
# Frontディレクトリ配下のソースコードをAlpineのAppディレクトリ配下にコピーする
COPY . .
EXPOSE 3000
# TELEMETRYへのデータ送信は現段階では不要なのでdisabledにしている
ENV NEXT_TELEMETRY_DISABLED=1
# ＮＰＭ　ＲＵＮ　ＤＥｖのコマンド実行
CMD ["npm", "run", "dev"]
