CC = gcc
SHELL := /usr/bin/env
.SHELLFLAGS := -S bash -c

CFLAGS = -std=c2x -Wall -Wextra -Wpedantic -pedantic-errors -fanalyzer -Wanalyzer-too-complex -ggdb -g3 -O0

CFLAGS += $$(curl-config --cflags)
LDLIBS += $$(curl-config --libs)
LDFLAGS +=

SOURCES := $(wildcard *.c)

.PHONY: all c clean val
.DELETE_ON_ERROR:
.ONESHELL:

all: main

c clean:
	@-rm -rv main

val:
	$(MAKE) all
	valgrind --leak-check=yes ./main