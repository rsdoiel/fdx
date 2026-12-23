
# Action Items

## Next

- [ ] Review XML output from ToXML() after a FromFountain() call, see where I need to add mapping for Text elements and embedded styling
- [ ] validate that I am producing fdx files that Final Draft, FadeIn and Trelby can read
- [ ] Add support to render as YAML
- [ ] `DialogueBreaks` has a field named `XMLNAme` (typo for `XMLName`); renaming it is an API change, so decide whether it waits for a major version.

## Someday, Maybe

- [ ] Compile to WASM module then wrap for TypeScript
- [ ] Add fdx2json, json2fdx
- [ ] Add fdx2yaml, yaml2fdx
- [ ] Write and fdx2html using [scrippets](https://fountain.io/scrippets) approach
- [ ] Left/Right alignment should be respected based based on Paragraph Type
- [ ] Plaintext formatting needs to be pickup and respected from whole FinalDraft document (e.g. respect definitions, Layout, etc)
- [ ] Screen Headers and Footers can have Text, Dynamic, SceneProperties in any order, right now converting back to XML renders them in fixed order because they are ignored when rendering and plaintext
