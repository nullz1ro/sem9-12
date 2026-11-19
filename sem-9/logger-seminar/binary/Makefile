.DEFAULT_GOAL := all

CXX := g++
CXXFLAGS := -std=c++17 -O2 -Wall -Wextra -I../dep-v1

LOGGER_DIR ?= /usr/local/lib
LDFLAGS := -L$(LOGGER_DIR)
LDLIBS := -llogger

PREFIX ?= /usr/local

.PHONY: all clean install

all: screamer

screamer: main.cpp ../dep-v1/logger.h $(LOGGER_DIR)/liblogger.so
	$(CXX) $(CXXFLAGS) main.cpp $(LDFLAGS) $(LDLIBS) -o $@

install: all
	install -d $(PREFIX)/bin
	install -m 755 screamer $(PREFIX)/bin/screamer

clean:
	rm -f screamer
