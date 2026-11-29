---
title: fdx
abstract: |-
  A Go package and command line programs for working with fdx XML files used by Screen Writing software.
authors:
  - family_name: Doiel
    given_name: R. S.
    id: https://orcid.org/0000-0003-0900-6903


maintainer:
  - family_name: Doiel
    given_name: R. S.
    id: https://orcid.org/0000-0003-0900-6903

repository_code: https://github.com/rsdoiel/fdx
version: 1.0.6
license_url: https://www.gnu.org/licenses/agpl-3.0.txt

programming_language:
  - Go >= 1.27.4

keywords:
  - GitHub
  - text markup
  - screen play

date_released: 2026-11-28
---

About this software
===================

## fdx 1.0.6

A maintenance and bug-fix release; the package API is unchanged. Paragraph.String joins a paragraph's text runs into one line, so a Final Draft file that carries one run per word (or one per style change) no longer reads back as broken characters and dialogue in Fountain (pull request #3). release.bash and release.ps1 resume an interrupted draft release (workspace DR-0013). The documentation website is published for the Markdown web: index.md, /.well-known/toc.opml and a Markdown alternate link on each page. The help text of fdx2txt and txt2fdx starts with YAML front matter. Go 1.27.4 is the minimum version.

## Authors

- [R. S. Doiel](https://orcid.org/0000-0003-0900-6903)




## Maintainers

- [R. S. Doiel](https://orcid.org/0000-0003-0900-6903)


A Go package and command line programs for working with fdx XML files used by Screen Writing software.

- [License](https://www.gnu.org/licenses/agpl-3.0.txt)
- [Code Repository](https://github.com/rsdoiel/fdx)
  - [Issue Tracker](https://github.com/rsdoiel/fdx/issues)

## Programming languages

- Go >= 1.27.4




## Software Requirements

- Go >= 1.27.4
- github.com/rsdoiel/fountain >= 1.0.4
- gopkg.in/yaml.v3 >= 3.0.1


## Software Suggestions

- CMTools >= 0.0.45b
- Pandoc >= 3.9
- GNU Make >= 3


