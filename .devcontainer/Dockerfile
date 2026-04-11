FROM ubuntu:24.04@sha256:d1e2e92c075e5ca139d51a140fff46f84315c0fdce203eab2807c7e495eff4f9

RUN \
    apt-get update && \
    apt-get install -y --no-install-recommends \
        build-essential \
        curl \
        tar \
        git \
        unzip \
        ca-certificates \
        build-essential \
        bash-completion \
        software-properties-common

#
# golang
#
ENV GOVERSION=1.24
ENV GOPATH=/opt/golang
ENV PATH=$PATH:${GOPATH}/bin:/usr/lib/go-${GOVERSION}/bin:opt/bin
RUN \
    add-apt-repository ppa:longsleep/golang-backports \
    && apt-get update \
    && apt-get install -y \
        golang-${GOVERSION} \
    && mkdir -p $GOPATH/bin

#
# golangci-lint
#
ENV GOLANGCI_LINT_VERSION=v1.64.8
RUN curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/master/install.sh \
    | sh -s -- -b /usr/local/bin ${GOLANGCI_LINT_VERSION}

#
# utils
#
RUN \
    apt-get install -y --no-install-recommends \
        less \
        libxml2-utils \
        vim \
        openssh-client
