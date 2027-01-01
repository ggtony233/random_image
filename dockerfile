# 构建阶段
FROM golang:1.26.3-alpine3.22   AS builder
WORKDIR /builder
COPY . .

# 设置代理和依赖
RUN go env -w GOPROXY=https://goproxy.cn,direct && go mod tidy

RUN CGO_ENABLED=0 GOOS=linux go build -o randomimage main.go && chmod +x randomimage
FROM busybox:1.38.0-uclibc

# 设置时区：直接使用 POSIX 格式，无需安装 tzdata
#ENV TZ=CST-8

# 创建工作目录（WORKDIR 会自动创建，所以不需要 mkdir）
WORKDIR /app

# 从构建阶段拷贝可执行文件
COPY --from=builder /builder/randomimage /app/
ENV LANG C.UTF-8
ENV LANGUAGE C.UTF-8
ENV LC_ALL C.UTF-8
EXPOSE 8080
CMD ["/app/randomimage"]
## 最小镜像阶段
#FROM alpine:latest
#ENV TZ=Asia/Shanghai
#RUN sed -i 's/dl-cdn.alpinelinux.org/mirrors.ustc.edu.cn/g' /etc/apk/repositories \
#    && apk update && apk add --no-cache tzdata && rm -rf /var/cache/apk/* \
#    && mkdir /app &&ln -snf /usr/share/zoneinfo/$TZ /etc/localtime && echo $TZ > /etc/timezone
#WORKDIR /app
#
## 拷贝可执行文件
#COPY --from=builder /builder/randomimage /app/
#
#EXPOSE 8080
#CMD ["/app/randomimage"]