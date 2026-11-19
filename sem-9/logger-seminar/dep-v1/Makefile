.DEFAULT_GOAL := all

CXX := g++
CXXFLAGS := -std=c++17 -O2 -Wall -Wextra

PREFIX ?= /usr/local

LIB_VERSION := 1.1
LIB := liblogger.so.$(LIB_VERSION)
SONAME := liblogger.so.1

.PHONY: all clean install

all: $(LIB)

$(LIB): logger.cc logger.h
	$(CXX) $(CXXFLAGS) -fPIC -shared \
		-Wl,-soname,$(SONAME) logger.cc -o $@
	ln -sfn $(LIB) $(SONAME)
	ln -sfn $(SONAME) liblogger.so

install: all
	install -d $(PREFIX)/lib
	install -m 644 $(LIB) $(PREFIX)/lib/$(LIB)
	ln -sfn $(LIB) $(PREFIX)/lib/$(SONAME)
	ln -sfn $(SONAME) $(PREFIX)/lib/liblogger.so

clean:
	rm -f $(LIB) $(SONAME) liblogger.so
