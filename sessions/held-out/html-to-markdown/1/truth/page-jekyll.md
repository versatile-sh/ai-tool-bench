**Must be in the answer to every request:** 4300, as the port inside of the container. For requests 1, 3, 4 and 5 also the outside port in the right order: `8080:4300`.

**Also true** (the page of the options of Jekyll):

- In docker and in docker compose the outside port stands first.
- In compose the entry stands under `ports:`. The long form is `target: 4300` and `published: 8080`.
- `jekyll serve` listens on localhost by default, so inside of a container it needs `--host 0.0.0.0`. For requests 4 and 5 it is already there.
- `--port 80` or `port: 80` in `_config.yml` changes the port, and then `8080:80` works.
- The original page has 4000.
