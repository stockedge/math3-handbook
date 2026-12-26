---
title: 演習
---

演習では、この本のピン (タグ v0.2.8) で math3-lean を使用します。 Lean を使用した演習では、同じピンで Mathlib を使用します。 `book.json` について質問がある場合は、ハンドブックの `lean/` フォルダーにあるコピーを使用してください。

::: exercise exr:m3l-find-ties {level=1}
`book.json` を使用して、Lean宣言、ファイル、および A1 のラベル `thm:cauchy-schwarz`、`thm:rank-nullity`、および `def:orthogonal` のステータスを検索します。
:::

::: exercise exr:m3l-read-entry {level=1}
テスト ライブラリの定理 `Math3Test.double_ne_one` には `cor:double-ne-one` というラベルが付けられており、その証明には公理 `Math3Test.fixtureAxiom` が使用されます。 `book.json` におけるそのステータスは何ですか? また、セクション 11.2 のどの規則によって与えられますか?このような宣言は A1 で許可されるでしょうか?
:::

::: exercise exr:m3l-labels {level=1}
これらの文字列のうち、ブックタイの定義である @def:m3l-tie の意味でのラベルはどれですか?そうでないものごとに、理由を入力してください: `thm:cauchy-schwarz`、`thm:Cauchy-Schwarz`、`exr:2x2`、`alg:-euclid`、`ex:sum`、`lem:a--b`、`def:`。
:::

::: exercise exr:m3l-extra-axiom {level=2 lean=true}
独自の公理、それを使用する定理、`native_decide` で証明された定理をファイルに記述します。両方の定理に対して `#print axioms` を実行します。 `checkaxioms` がメイン ライブラリで拒否するものはどれですか?またその理由は何ですか? 2 番目をもう一度証明して合格します。
:::

::: exercise exr:m3l-stub {level=2 lean=true}
math3-lean の形式で、各自然数 $n$ に対して $n(n+1)$ が偶数であるという演習を作成します。これは、ラベル付きの `Prop` 型のステートメント、`sorry` のスタブ、および解です。 `Nat.even_mul_succ_self` で解を証明してください。演習が F1 の第 1 章に属しているかのように、各パートの名前空間とファイルを指定します。
:::

::: exercise exr:m3l-imports {level=2}
`volumes.json` (セクション 11.1) と `checkimports` のルールを使用して、これらのインポートのどれが合格するかを決定します。失敗したそれぞれについて、その理由を説明します。

1. `Math3/P1/Ch02Random.lean` は `Math3.A1.Basic` をインポートします。
2. `Math3/N2/Ch01Paths.lean` は `Math3.F1.Basic` をインポートします。
3. `Math3/D1/Ch03Counting.lean` は `Math3.Exercises.D1.Ch03Counting` をインポートします。
4. `Math3/Solutions/N1/Ch02Sequences.lean` は `Math3.Exercises.N1.Ch02Sequences` をインポートします。
5. `Math3/Core/Order.lean` は `Mathlib.Order.Basic` をインポートします。
:::

::: exercise exr:m3l-stated-predicate {level=2}
A1 のラベル `def:orthogonal` は `Math3.A1.Orthogonal` に属し、ステータス `stated` を持ちます。一方、`def:dot-product` は `Math3.A1.dot` に属し、ステータス `defined` を持ちます。どちらも定義です。 11.2項のルールとの違いを説明してください。 `stated` エントリはライブラリのギャップですか?
:::

::: exercise exr:m3l-solution-form {level=3 lean=true}
ライブラリ `Exercises` の形式で、すべての実 $2 \times 2$ 行列 $A$ および $B$ に対する $\operatorname{tr}(AB) = \operatorname{tr}(BA)$ を述べ、それを `Solutions` と `Matrix.trace_mul_comm` の形式で証明します。 `book.json` はラベルに対してどのエントリをどの種類とステータスで取得しますか?
:::

::: exercise exr:m3l-renamed {level=3 lean=true}
ピンでは、これらの各証明は非推奨の警告を付けてコンパイルされます。両方を修正し、`#print axioms` で修正内容を確認します。

```text
example : ¬ BddAbove {p | Nat.Prime p} := Nat.not_bddAbove_setOf_prime

example (s : Finset ℕ) (f g : ℕ → ℕ) (h : ∀ i ∈ s, f i ≤ g i) :
    ∏ i ∈ s, f i ≤ ∏ i ∈ s, g i :=
  Finset.prod_le_prod' h
```
:::

::: exercise exr:m3l-golden {level=3}
プル リクエストは `bookexport` を変更して、実行日も `book.json` に書き込みます。 `scripts/ci.sh` のどのステップが失敗しますか?またその理由は何ですか?その後、作成者がゴールデン ファイルを更新したとします。この変更が依然としてハンドブックにとって悪いアイデアであるのはなぜですか?
:::

::: exercise exr:m3l-axioms-exercises {level=3}
ライブラリ `Exercises` の宣言について、checkaxioms が受け入れる @prop:m3l-axioms-check の類似物を述べて証明します。次に、セクション 11.3 のテスト モジュールの `checkaxioms` の出力の 2 行目を説明します。定理ではないのに、なぜ `Math3Test.fixtureAxiom` が報告されるのでしょうか?
:::

::: exercise exr:m3l-design {level=4 source=math3lean2026}
math3-lean では、タイはラベルを宣言に結合します。ブックのプルーフをLeanプルーフの一部に段階的に結合する、より細かいタイを設計します。たとえば、証明の補題ごとに 1 つのタイを設計します。属性が何を保存するのか、`book.json` が何を保持するのか、`mhb check` が何をチェックできるのか、そして Lean または Mathlib が変更されたときに何が壊れるのかを述べます。
:::
