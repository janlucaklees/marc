# Changelog

## [0.2.0](https://github.com/janlucaklees/marc/compare/v0.1.0...v0.2.0) (2026-12-26)


### Features

* add -u/--unpaged flag for single-page PDF output ([c2f6e5c](https://github.com/janlucaklees/marc/commit/c2f6e5c00b737c20297cf00035e4de9263d32b09))
* add a skill that lets Claude make PDFs with marc ([4b451f7](https://github.com/janlucaklees/marc/commit/4b451f7370b237624094f27da4527b1c8d969d36))
* bootstrap starter template/config and skip needless prompts ([73f40ae](https://github.com/janlucaklees/marc/commit/73f40aeac5b4079f66079512bbd9b205d7386a55))
* control template auto-selection via default_template config ([2400017](https://github.com/janlucaklees/marc/commit/24000173e692d9be4efca4ab422fd045fd6293ca))
* default PDF output path from input basename ([5b44168](https://github.com/janlucaklees/marc/commit/5b441689b2a99827b48db30380b730808db5046d))
* detect Chrome/Chromium app bundles on macOS ([ca9a3ef](https://github.com/janlucaklees/marc/commit/ca9a3ef2ff0c12c28b6b715aa4ecef08687f2e47))
* get marc ready for its first release ([40a807d](https://github.com/janlucaklees/marc/commit/40a807dd90657570643cc912df0e1efde2b43747))
* load marc config.toml (pandoc_bin/chromium_bin overrides) ([b6c97e7](https://github.com/janlucaklees/marc/commit/b6c97e712084d779696dc22ddca71906d2e00d2f))
* resolve and interactively prompt for marc templates ([3579528](https://github.com/janlucaklees/marc/commit/3579528ffe8d032cbb373a9d060d458107b37eee))
* resolve pandoc/chromium binaries from config or PATH ([611dca3](https://github.com/janlucaklees/marc/commit/611dca376ceed60e668b57b426497d8ec2b59f5c))
* scaffold marc Go module, port newpage/title preprocessing ([fcdc7de](https://github.com/janlucaklees/marc/commit/fcdc7de65f28310db18dc32566e307a942f227f5))
* warn when a page without breaks is too long for a PDF ([ccdefa0](https://github.com/janlucaklees/marc/commit/ccdefa0656c146d4b5ab914da66037164ba1c33e))
* wire up marc CLI (render pipeline + flag parsing) ([b638d9a](https://github.com/janlucaklees/marc/commit/b638d9a25df6cc86faa28f3124a0888d8510cf50))


### Bug Fixes

* accept \newpage directly below a paragraph ([e867bda](https://github.com/janlucaklees/marc/commit/e867bda83ed37f75080d07a0a57cfc674b1a209b))
* address Important findings from final branch review (behavior) ([231b33b](https://github.com/janlucaklees/marc/commit/231b33b74a379cb1dc78b1441f7800469d8c5d2f))
* find Brave under its short name ([a4ec8cc](https://github.com/janlucaklees/marc/commit/a4ec8ccab8449aed7ae53c96a9d0aa5cca51d8b6))
* insert the unpaged measuring script before the real &lt;/body&gt; ([1ddd33f](https://github.com/janlucaklees/marc/commit/1ddd33f281adc1271acf3ad7cdaf7db2112ea368))
* keep -u on one page when the text has page breaks ([cfef8e1](https://github.com/janlucaklees/marc/commit/cfef8e18301456ba2cd0f3b0c81b284f99180ceb))
* keep page breaks, wide tables and full-width pictures intact ([496c8f1](https://github.com/janlucaklees/marc/commit/496c8f196cd88e6b50dd33ca39d22bf7b09d1d09))
* keep the braces of \newpage{} in code ([3b5ea10](https://github.com/janlucaklees/marc/commit/3b5ea10e927cca54614df5806e9f3237cbcd4483))
* keep the user's design in PDFs without pages ([99ff82f](https://github.com/janlucaklees/marc/commit/99ff82ffe2400942fc3af4a584b559d0a46dff73))
* keep unpaged PDFs on one page when code lines wrap ([5c713f7](https://github.com/janlucaklees/marc/commit/5c713f7ed792c643802571542586ef639aa32dd5))
* let the browser and pandoc do what marc did by rewriting text ([e24fb6d](https://github.com/janlucaklees/marc/commit/e24fb6df4f12229043f268c14757697b278d507b))
* render lists that directly follow a paragraph ([1ed07d0](https://github.com/janlucaklees/marc/commit/1ed07d067ae905554c60b6b3541b7b2beb5730d1))
* report success when marc prints its help ([1c78834](https://github.com/janlucaklees/marc/commit/1c78834aeabd4b11ed84cced6787b79e768797ea))
* start code at the left edge in PDFs without pages ([6aeaff8](https://github.com/janlucaklees/marc/commit/6aeaff8c1203b1a8f73474b6c66f234b5b53dc35))
* use go install for make install instead of manual copy ([993b24d](https://github.com/janlucaklees/marc/commit/993b24dd693975604824644eecce643e1d735dde))
