FROM golang:1.8.3

# add go bin to PATH
ENV PATH "$PATH:/go/bin/"

# install upx
COPY ./data/upx /usr/bin/

# replicate gopath
COPY . /go/src/github.com/sfdcsec/meatpistol

# fetch golang libs
RUN cd /go/src/github.com/sfdcsec/meatpistol && make clean && make install

# run 
WORKDIR /go/src/github.com/sfdcsec/meatpistol
CMD mpfd
