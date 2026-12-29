import sys


def closed(event, _):
    if event in ("socket.connect", "socket.getaddrinfo"):
        raise OSError("no network")


sys.addaudithook(closed)
