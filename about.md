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
version: 1.0.7
license_url: https://www.gnu.org/licenses/agpl-3.0.txt

programming_language:
  - Go >= 1.27.5

keywords:
  - GitHub
  - text markup
  - screen play

date_released: 2026-12-23
---

About this software
===================

## fdx 1.0.7

Conversion fixes between Fountain and Final Draft, some of which change what is written. FromFountain no longer writes blank lines as Empty paragraphs, removes Fountain's forcing markers, writes lyrics as Singing and centered text as a centered Action paragraph, and keeps Notes on the title page. The plain text form writes the title page with Fountain keys, so it is not read back as action, and adds forcing markers where the text needs them. Requires fountain 1.0.6, which reads some scripts differently. Go 1.27.5 is the minimum version.

## Authors

- [R. S. Doiel](https://orcid.org/0000-0003-0900-6903)




## Maintainers

- [R. S. Doiel](https://orcid.org/0000-0003-0900-6903)


A Go package and command line programs for working with fdx XML files used by Screen Writing software.

- [License](https://www.gnu.org/licenses/agpl-3.0.txt)
- [Code Repository](https://github.com/rsdoiel/fdx)
  - [Issue Tracker](https://github.com/rsdoiel/fdx/issues)

## Programming languages

- Go >= 1.27.5




## Software Requirements

- Go >= 1.27.5
- github.com/rsdoiel/fountain >= 1.0.6
- gopkg.in/yaml.v3 >= 3.0.1


## Software Suggestions

- CMTools >= 0.0.45b
- Pandoc >= 3.9
- GNU Make >= 3


