#
# NOTE: THIS DOCKERFILE IS GENERATED VIA "apply-templates.sh"
#
# PLEASE DO NOT EDIT IT DIRECTLY.
#

ARG REPO=mcr.microsoft.com/oss/go/microsoft/golang
# It's easy to download Go and install it in server core, but not nanoserver. So, to build
# nanoserver, copy over the server core installation.
ARG DOWNLOADER_TAG=1.26.12-1-windowsservercore-ltsc2022
FROM $REPO:$DOWNLOADER_TAG AS downloader

FROM mcr.microsoft.com/windows/nanoserver:ltsc2022

SHELL ["cmd", "/S", "/C"]

# no Git installed (intentionally)
#  -- Nano Server is "Windows Slim"

# for 1.17+, we'll follow the (new) Go upstream default for install (https://golang.org/cl/283600), which frees up C:\go to be the default GOPATH and thus match the Linux images more closely (https://github.com/docker-library/golang/issues/288)
ENV GOPATH C:\\go
# HOWEVER, please note that it is the Go upstream intention to remove GOPATH support entirely: https://blog.golang.org/go116-module-changes

# PATH isn't actually set in the Docker image, so we have to set it from within the container
USER ContainerAdministrator
RUN setx /m PATH "%GOPATH%\bin;C:\Program Files\Go\bin;%PATH%"
USER ContainerUser
# doing this first to share cache across versions more aggressively

ENV GOLANG_VERSION 1.26.12

# Docker's Windows path parsing is absolutely *cursed*; please just trust me on this one -Tianon
COPY --from=downloader ["C:\\\\Program Files\\\\Go","C:\\\\Program Files\\\\Go"]
# sort converts Go's LF to the CRLF that findstr /X requires.
RUN set "GOTOOLCHAIN=local" && set "GODEBUG=ms_version=1" && \
	(go version | sort | findstr /X /C:"go version go1.26.12-1-microsoft windows/amd64") || \
	(echo Unexpected Go version from Server Core image & exit /b 1)

WORKDIR $GOPATH
