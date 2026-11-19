.DEFAULT_GOAL := all

CXX := g++
CXXFLAGS := -std=c++17 -O2 -Wall -Wextra -Iinclude

PREFIX ?= /usr/local
DESTDIR ?=

PACKAGE_VERSION ?= 1.0.0
LIB_VERSION ?= 1.1

SONAME := liblogger.so.1
BUILD := build

LIB := $(BUILD)/liblogger.so.$(LIB_VERSION)
BIN := $(BUILD)/screamer

ARCH := $(shell dpkg --print-architecture)
PKGROOT := $(BUILD)/package
DEB := dist/screamer_$(PACKAGE_VERSION)_$(ARCH).deb

.PHONY: all clean install pack

all: $(BIN)

$(BUILD):
	mkdir -p $@

$(LIB): src/logger.cc include/logger.h | $(BUILD)
	$(CXX) $(CXXFLAGS) -fPIC -shared \
		-Wl,-soname,$(SONAME) src/logger.cc -o $@
	ln -sfn $(notdir $(LIB)) $(BUILD)/$(SONAME)
	ln -sfn $(SONAME) $(BUILD)/liblogger.so

$(BIN): src/main.cpp include/logger.h $(LIB)
	$(CXX) $(CXXFLAGS) src/main.cpp \
		-L$(BUILD) -llogger -o $@

install: all
	install -d $(DESTDIR)$(PREFIX)/bin
	install -d $(DESTDIR)$(PREFIX)/lib
	install -m 755 $(BIN) $(DESTDIR)$(PREFIX)/bin/screamer
	install -m 644 $(LIB) \
		$(DESTDIR)$(PREFIX)/lib/$(notdir $(LIB))
	ln -sfn $(notdir $(LIB)) \
		$(DESTDIR)$(PREFIX)/lib/$(SONAME)
	ln -sfn $(SONAME) \
		$(DESTDIR)$(PREFIX)/lib/liblogger.so

pack: all
	rm -rf $(PKGROOT)
	$(MAKE) install PREFIX=/usr/local DESTDIR="$(CURDIR)/$(PKGROOT)"
	install -d $(PKGROOT)/DEBIAN dist
	printf '%s\n' \
		'Package: screamer' \
		'Version: $(PACKAGE_VERSION)' \
		'Section: utils' \
		'Priority: optional' \
		'Architecture: $(ARCH)' \
		'Maintainer: Seminar <seminar@example.com>' \
		'Depends: libc6, libstdc++6, libgcc-s1' \
		'Description: Screamer with a shared logger library' \
		> $(PKGROOT)/DEBIAN/control
	printf '%s\n' 'activate-noawait ldconfig' \
		> $(PKGROOT)/DEBIAN/triggers
	dpkg-deb --root-owner-group --build $(PKGROOT) $(DEB)
unpack:
	apt install ./

clean:
	rm -rf $(BUILD)
