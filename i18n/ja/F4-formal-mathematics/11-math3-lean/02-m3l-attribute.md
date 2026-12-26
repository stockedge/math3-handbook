---
title: 属性本
---

この本のステートメントと math3-lean の宣言は、ステートメントのラベルという 1 つの文字列で結合されます。

## ネクタイ

::: definition def:m3l-tie (Book tie) {lean="none: a relation between a text and a Lean project, not a Lean object"}
**ブック タイ** は、ハンドブックのラベルと名前空間 `Math3` 内の math3-lean の宣言のペアであり、宣言には属性 `@[book "label"]` が含まれます。ラベルの形式は `kind:slug` です。種類は、`def`、`thm`、`prop`、`lem`、`cor`、`alg`、`exr`のいずれかです。スラグは空ではなく、小文字、数字、ハイフンのみを含み、ハイフンで開始または終了しません。
:::

同点は、その宣言がそのラベルが付いたステートメントのLean形式であることを示します。 Markdown は Lean 宣言に名前を付けることはありません。そのため、Lean で名前を変更してもテキストは何も変更されません。ラベルはリリース後に変更されないため、Lean側が移動する間、タイは有効なままになります。

これは、ピンでチェックされた math3-lean 形式のファイルです。 Mathlib の 2 つの狭いモジュールと、属性を作成するモジュール `Math3.Core` をインポートします。

```lean
import Mathlib.Algebra.BigOperators.Intervals
import Mathlib.Tactic.Ring
import Math3.Core

namespace Math3.F4

/-- **Theorem (odd numbers and squares).** For each natural number $n$,
$2n + 1 + n^2 = (n + 1)^2$. -/
@[book "thm:m3l-odd-square"]
theorem odd_add_sq (n : ℕ) : 2 * n + 1 + n ^ 2 = (n + 1) ^ 2 := by
  ring

end Math3.F4
```

この属性は、Lean がファイルを読み取るときにラベルの形式をチェックします。大文字のラベル、またはスラッグに `_` という記号が含まれるラベルでは、ラベルでエラーが発生します。

```text
error: `Thm:m3l-odd-square` is not a book label: write `kind:slug`, with a kind of def, thm, prop, lem, cor, alg, exr and a slug of lower case letters, digits and hyphens
```

名前空間 `Math3` の外の宣言にはラベルをまったく付けることができません。

```text
error: only a declaration in the namespace `Math3` can carry `@[book]`
```

この属性は *パラメトリック属性* です。Lean は、それを含む宣言ごとに 1 つの文字列を保存し、これらの文字列をモジュールのコンパイル済みファイルに書き込みます。したがって、ラベルはライブラリとともに移動し、ライブラリをインポートするプログラムはラベルをすべて読み取ることができます。 Lean の詳細の 1 つは、レイアウトを形成することです。モジュールが登録する属性は、それをインポートするモジュールでのみ機能します。これが、属性がコアにあり、テストが独自のライブラリにある理由です。

## ファイル book.json

プログラム `lake exe bookexport` は、ライブラリをインポートし、すべての宣言を調べて、関連付けられた宣言ごとに 1 つのエントリを `book.json` に書き込みます。ここでは、セクション 11.3 のゴールデン ファイルに保持されているテスト ライブラリの定理のエントリを示します。

```json
{
 "name": "Math3Test.double_add",
 "label": "thm:double-add",
 "kind": "theorem",
 "library": "Math3Test",
 "module": "Math3Test.Fixture",
 "file": "Math3Test/Fixture.lean",
 "lines": [27, 32],
 "statement": "Math3Test.double_add (m n : Nat) : Math3Test.double (m + n) = Math3Test.double m + Math3Test.double n",
 "axioms": ["propext", "Quot.sound"],
 "complete": true,
 "status": "proved"
}
```

このエントリには、ボリューム、docstring、フィールド `sorry`、`proves`、および `deprecated` もあります。それらはここでは省略されており、ファイルには別の順序でフィールドがリストされています。 @fig:m3l-attribute は、宣言とそのエントリを並べて配置します。

::: figure fig:m3l-attribute {fig=f4-m3l-attribute width=1.0}
`Math3Test/Fixture.lean` の 27 行目から 32 行目と、`book.json` のエントリの一部のフィールド。ラベル、名前、ファイル、行、公理は宣言から得られます。それらから種類とステータスを計算します。
:::

ステータスは種類、公理の順に続きます。公理に `sorryAx` が含まれる場合、ステータスは `sorry` になります。それ以外の場合、3 つの標準的な公理を超える公理が含まれている場合、それは `axiom` になります。それ以外の場合、定理は `proved`、タイプが `Prop` で終わる定義は `stated`、その他の定義は `defined` です。

ステートメントは証明の前に来ることがあります。この場合、それはラベルが付いたタイプ `Prop` の `def` となり、そのタイプの後の定理にも同じラベルが付けられます。この定理では、フィールド `proves` がステートメントに名前を付けます。テストには、`Math3Test.NoLargest` と `Math3Test.noLargest` というペアがあります。

ピンには、`book.json` には 1398 個のエントリがあります。821 個が証明され、305 個が記述され、272 個が定義されています。`sorry` やその他の公理はありません。記載されている 305 個のエントリは、47 個の演習と、タイプが `Prop` で終わる `Math3.A1.Orthogonal` などの述語の定義です。

::: check chk:m3l-attribute
1. `exr:2x2-inverse`、`rmk:note`、`def:dot-product-` のどれがラベルですか?
2. 証明に `Classical.choice` と `sorry` を使用する定理はどのような状態になりますか?
3. Lean宣言の名前を変更しても本の本文は変更されないのはなぜですか?
:::
