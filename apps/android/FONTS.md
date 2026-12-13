# Bundled fonts

All three are under the SIL Open Font License 1.1 and come from the public
`google/fonts` repository.

| File in `app/src/main/res/font/` | Source                            | Change                                                           |
| -------------------------------- | --------------------------------- | ---------------------------------------------------------------- |
| `hanken_grotesk.ttf`             | Hanken Grotesk (variable, weight) | none                                                             |
| `fraunces_italic_500.ttf`        | Fraunces Italic                   | instanced at weight 500, SOFT 100, WONK 0, opsz 24; Latin subset |
| `tiro_devanagari_hindi.ttf`      | Tiro Devanagari Hindi Regular     | subset to Devanagari, Basic Latin and punctuation                |

The instance and subsets were cut with `fontTools` (`varLib.instancer`,
`subset`).
