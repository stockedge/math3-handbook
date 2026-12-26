---
title: 概要
---

- math3-lean は、各ボリュームのライブラリ、`Math3Core`、ライブラリ `Exercises` および `Solutions` を備えた 1 つの Lake パッケージです。ファイル `volumes.json` はボリュームのグラフを提供し、ファイルはそのボリュームが必要とするボリュームのみを、直接または他のファイルを通じてインポートできます。
- ブック タイ (@def:m3l-tie) は、ハンドブックのラベルを、属性 `@[book "label"]` を持つ名前空間 `Math3` の宣言に結合します。属性は `kind:slug` 形式をチェックします。テキストはラベルのみに名前を付けるため、Lean で名前を変更してもテキストは何も変更されません。
- `bookexport` は、名前、ファイル、行、ステートメント、公理、種類、ステータスとともに各タイを `book.json` に書き込みます。ステータスは、`sorry`、`axiom`、`proved`、`stated`、または `defined` です。
- `checkaxioms` は、`#print axioms` が 3 つの標準公理 (@prop:m3l-axioms-check、checkaxioms が受け入れるもの) のみをリストする場合に、メイン ライブラリの宣言を正確に受け入れます。 `Exercises` のラベルのないスタブのみが `sorry` を使用できます。 `checkimports` は `volumes.json` に対してインポートをチェックし、ゴールデン テストは `bookexport` をチェックします。
- `scripts/ci.sh` は、各プル リクエストですべてのチェックを順番に実行します。メイン ライブラリは `--wfail` でビルドされるため、警告 (非推奨) が表示され、ビルドが停止します。
- ツールチェーン ピン (@def:m3l-toolchain-pin) は、Lean と各パッケージを固定します。 math3-lean では、`lean-toolchain` であり、`lakefile.toml` および `lake-manifest.json` のタグです。 `EDITION` は、ハンドブックの math3-lean のコミットを固定します。
- Lean と Mathlib は毎月リリースされます。バンプはそれ自体のプル リクエストであり、ほとんどの中断は名前が変更された補題から生じます。最初は非推奨のエイリアスで、6 か月後には不明な名前になります。修正は新しい名前です。
- `lean=true` の演習は、スタブのある `Exercises` の `Prop` タイプのステートメントと、`Solutions` の証明で、すべて 1 つのラベルで結合されています。
