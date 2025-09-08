.PHONY: docs c clean

docs:
	doxygen Doxyfile

c clean:
	rm -rvf docs