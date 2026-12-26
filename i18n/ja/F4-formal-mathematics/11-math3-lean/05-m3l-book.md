---
title: 本からリーンへ、そしてまた戻る
---

このセクションでは、本の説明からLean形式へ、そして `book.json` から読んだ PDF へ戻るという両方向の関係をたどります。

## 声明とその結びつき

A1 のマークダウンでは、線形マップのランク帰無定理はラベルが付いたブロックであり、それ以上のものはありません。

```markdown
::: theorem thm:rank-nullity-maps (Rank-nullity theorem)
Let $V$ be a vector space of finite dimension, and let $T \colon V \to W$ be linear. ...
:::
```

ピンの `book.json` では、ラベル `thm:rank-nullity-maps` は、`Math3/A1/Ch06LinearMaps.lean` の 164 行目から 172 行目の定理 `Math3.A1.finrank_eq_finrank_ker_add_finrank_range` に属し、ステータスは `proved` です。この本が作成されると、PDF には定理の後に小さなマークとこの名前が印刷され、公式ステートメントの付録にはそれがリストされます。

ハンドブックのツール `mhb check` は、テキストの側面からタイをチェックします。各定義、定理、命題、補題、および帰結には、`book.json` の同点または理由 `lean="none: ..."` が必要です。Lean コードはテキストの後に続き、後から表示される可能性があるため、欠落しているものは警告です。宣言に `sorry` または別の公理が含まれる同点は、学校および学部レベルでの欠陥となります。本書の多くの記述はLeanそのものに関するものであり、@def:m3l-tie が示すように、それらには理由があります。

## 本からLeanへのエクササイズ

`lean=true` マークの付いた演習には 3 つのフォームがあり、1 つのラベルがそれらを結合します。 @fig:m3l-exercise-flow は、A1 の演習 `exr:eig-commuting` の後に続きます。

::: figure fig:m3l-exercise-flow {fig=f4-m3l-exercise-flow width=1.0}
3か所で1回のエクササイズ。本ではそれを言葉で述べています。ライブラリ `Exercises` は、`sorry` のスタブの隣に、ラベルが付いたタイプ `Prop` の `def` としてそれを示します。ライブラリ `Solutions` が同じラベルでそれを証明しています。 `book.json` には、ラベルに 2 つのエントリがあります。ステータス `stated` の演習と、ステータス `proved` のソリューションです。
:::

これは、ピンでチェックされたファイル内の小さな演習の同じパターンです。このステートメントにはラベルが付いています。そうでないスタブは、`sorry` を保持します。

```lean
import Mathlib.Algebra.BigOperators.Intervals
import Mathlib.Tactic.Ring
import Math3.Core

namespace Math3.Exercises.F4

/-- **Exercise (sum of odd numbers).** The first `n` odd numbers add up to `n ^ 2`. -/
@[book "exr:m3l-odd-sum"]
def OddSum : Prop :=
  ∀ n : ℕ, ∑ i ∈ Finset.range n, (2 * i + 1) = n ^ 2

end Math3.Exercises.F4
```

```text
/-- Replace `sorry` by your proof. -/
theorem oddSum : OddSum := by
  sorry
```

ソリューションは別のライブラリと別の名前空間に存在し、演習のラベルが付いています。

```lean
namespace Math3.Solutions.F4

@[book "exr:m3l-odd-sum"]
theorem oddSum : Math3.Exercises.F4.OddSum := by
  intro n
  induction n with
  | zero => simp
  | succ k ih => rw [Finset.sum_range_succ, ih]; ring

end Math3.Solutions.F4
```

`checkaxioms` はスタブを受け入れます。これは、スタブが `Exercises` にあり、ラベルがないためです。 `sorry` を使用すると、ステートメントまたはソリューションが拒否されます。

## 演習に取り組む

Lean でボリュームの演習を行うには、math3-lean をクローンし、`lake exe cache get` を実行してコンパイルされた Mathlib をフェッチし、`lake build` を 1 回実行します。次に、`Math3/Exercises/` の章のファイルを開き、`sorry` を証明に置き換えて、`#print axioms` で確認します。解決策は `Math3/Solutions/` にあります。試してから読んでください。

## 絆はどこまで届くのか

@fig:m3l-coverage は、ライブラリのある各巻について、テキストの正式なステートメントとピンでのそれらの関係をカウントします。

::: figure fig:m3l-coverage {fig=f4-m3l-coverage width=1.0}
ピンにライブラリがある各ボリュームの正式なステートメントは、状態によって分割されます。`book.json` で結合され、理由 `lean="none: ..."` が伝達されるか、まだどちらでもない。 F1、A1、N1、S1、S11、および S23 の各ステートメントには、同点または理由があります。 A2、N2、および D1 にはライブラリがありますが、まだ関連付けられておらず、P1 はその第 8 章に関連付けられています。カウントは、ハンドブックのマークダウンと `book.json` のコピーから取得されます。
:::

最初の年の巻は、本文の後にLeanを書くLean信者によって、一度に 1 章ずつ結ばれるか、結ばれる予定です。このボリュームも同じ方法でライブラリを取得します。

::: check chk:m3l-book
1. どのLean宣言とファイルが `thm:rank-nullity-maps` に属しますか?
2. `checkaxioms` はスタブを受け入れるのに、`sorry` によるソリューションを受け入れないのはなぜですか?
3. @fig:m3l-coverage のどのボリュームに、関連付けも理由も与えられていないステートメントがありますか?
:::
