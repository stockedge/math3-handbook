---
title: 計画
---

形式化は、Lean の最初の行の前から始まります。私たちは数学を選択し、そのステートメントを順序付けし、何を構築するか、ライブラリから何を取得するかを決定する必要があります。このセクションでは、A1 の第 6 章でこれらの選択を行います。

## 公式化とは何か

::: definition def:fla-formalization (Formalization and formal statement) {lean="none: a notion about Lean files, not a Lean object"}
数学の**形式化**は、その定義、結果の記述とその証明を保持し、証明チェッカーが受け入れる形式言語のテキストです。 **正式なステートメント**は、その言語での 1 つの結果、つまり `Prop` 型の用語のステートメントであり、チェッカーはこれを読み取って、誰かが証明する前に型をチェックできます。
:::

この本では、正式言語は Lean with Mathlib です。形式化は 3 つの場所で失敗する可能性があります。定義は本の定義と異なる場合があります。ステートメントは、本に書かれていること以外のことを言うことができます。証明は失敗する可能性があります。チェッカーは、最初の 2 つではなく、3 番目の誤りを見つけます。つまり、ステートメントが意図したものであるかどうかではなく、証明がステートメントを証明していることをチェックします。したがって、形式化には、その定義とステートメントを読む人間が必要であり、その証明をチェックする人が必要です。このため、この章では、形式化する A1 のステートメントの隣に、それぞれの形式的なステートメントを A1 というラベルを付けて表示します。

## ステートメントとその順序

A1、第 6 章は 7 つのセクションから構成されています。この章では、最初の 4 つと 6 つ目の核心、つまり以下の表のステートメントを形式化します。基準の変更に関するセクション 6.5 とセクション 6.6 全体は演習 (@exr:fla-change-of-basis および @exr:fla-section-six) です。コンピュータグラフィックスに関するセクション 6.7 は省略されています。

| A1 の声明 |内容 |ここ |
| --- | --- | --- |
| @def:linear-map |和とスカラー倍数を保持するマップ | 9.2 |
| @prop:linear-map-rules | $T\mathbf{0} = \mathbf{0}$、$T(-\mathbf{v}) = -T\mathbf{v}$、組み合わせ | 9.2、@exr:fla-linear-map-rules |
| @prop:composition-linear |線形マップの構成は線形です。 9.2 |
| @def:kernel、@def:image |ゼロに送信されるベクトル、値 | 9.3 |
| @prop:kernel-image-subspaces |カーネルとイメージは部分空間です。 9.3 |
| @prop:kernel-injective |カーネルがゼロのときの単射 | 9.3 |
| @thm:matrix-of-map | $K^n$ から $K^m$ までの各線形マップは行列 | 9.4 |
| @thm:composition-matrix |組成物のマトリックスは積です。 9.4 |
| @def:rank-of-map、@def:nullity |イメージとカーネルの寸法 | 9.5 |
| @thm:rank-nullity-maps | $\dim V = \dim \ker T + \dim \operatorname{im} T$ | 9.6 |
| @cor:dimension-bounds |次元の境界 | @exr:fla-dimension-bounds |
| @cor:injective-iff-surjective |単射は全射です | 9.7 |
| @thm:isomorphic-iff-dimension |次元が等しいときは正確に同型 | 9.7 |

順序は証明から来ます。ステートメントは、その証明で使用されるステートメントの後でのみ証明できるため、各ステートメントからその証明で使用される各ステートメントに矢印を描きます。矢印は循環のない有向グラフを形成しており、@fig:fla-opening はそれを示しています。矢印に続く各順序は、ファイルの順序になります。この章は A1 の順序に従いますが、1 つ変更があります。セクション 6.3 の帰結は、階数帰無定理のみを必要とするため、セクション 6.4 の行列の後に来ます。

## 私たちが構築するものと取得するもの

この章は、A1 の第 6 章自体の数学を構築します。それは、線形マップの定義、カーネルとイメージの定義、マップの行列、および表内のすべての定理の証明です。これは、A1、第 4 章と第 5 章で提供されるフィールド、ベクトル空間、部分空間、基数、および次元をすべて Mathlib から取得します。 A1 を形式化したもので、第 5 章は独立した章であり、その理由についてはセクション 9.5 で詳しく説明されています。良いルールは、理解したいものを構築し、使用したいものを採用することです。

したがって、ファイルはベクトル空間に対する Mathlib の仮説から始まります。フィールド `K` 上のベクトル空間は、加算用のクラス `AddCommGroup V` とスカラー乗算用のクラス `Module K V` を持つ型 `V` です。第 4 章では、クラスを使用して仮説を述べるこの方法について説明しました。

```lean
variable {K V W : Type*} [Field K] [AddCommGroup V] [Module K V]
  [AddCommGroup W] [Module K W]
```

## ステートメントを最初に

まず最初に、ファイルのすべての正式なステートメントを、それぞれの証明 `sorry` とともに記述することをお勧めします。次に、Lean は、各ステートメントが `Prop` タイプの正しい用語であり、既知の名前と一致するタイプであることを確認し、各 `sorry` について警告します。以下は、カーネル、イメージ、次元に Mathlib の名前が付けられた、この形式のランク帰無定理です。

```text
open Module

theorem rank_nullity [FiniteDimensional K V] (T : V →ₗ[K] W) :
    finrank K V = finrank K (LinearMap.ker T) + finrank K (LinearMap.range T) := by
  sorry
```

```text
warning: declaration uses `sorry`
```

`sorry` に関する警告は、この段階では朗報です。この声明は理にかなっています。ファイルのすべてのステートメントでこの警告のみが表示されると、計画は完了し、証明は矢印に従う任意の順序で行うことができます。

::: pitfall pit:fla-missing-hypothesis (この本でかつて述べられていた仮説)
A1 はセクション 6.3 の冒頭で $V$ は有限次元であると述べ、その後はそれを繰り返しません。正式な声明にはそれを伝える必要があります。 `[FiniteDimensional K V]` がなければ、上記の記述は誤りであり、証拠は存在できません。 Mathlib では、補題 `Module.finrank_of_not_finite` により、`V` が無限次元の場合、`Module.finrank K V` は $0$ になります。 `V` の場合は積 `K × (ℕ → K)` を、`T` の場合は 2 番目の因子への射影を考えます。そのカーネル `K × {0}` には `finrank` $1$ があり、イメージ `ℕ → K` には `finrank` $0$ があり、`V` には `finrank` $0$ があります。ステートメントには $0 = 1 + 0$ と表示されます。
:::

`sorry` フェーズでは、各ステートメントを本に照らして読んだ場合にのみ、そのような欠陥が見つかります。チェッカーは、真のステートメントだけでなく、`sorry` を含む偽のステートメントも受け入れます。

## ファイルのレイアウト

第 11 章で説明するライブラリ math3-lean には、本の各章に 1 つのLean ファイルがあります。 A1、第6章のファイルは`Math3/A1/Ch06LinearMaps.lean`です。私たちのファイルはそのレイアウトに従っています。主な定義をリストするヘッダー コメント、すべての名前に対する 1 つの名前空間、および章の各セクションの見出しです。

```lean
/-!
# Linear maps

The definitions and theorems of A1, Chapter 6, built on the vector spaces of Mathlib.
-/

open Module

namespace F4

/-! ### Linear maps (Section 9.2) -/

/-! ### Kernel and image (Section 9.3) -/

/-! ### Matrices (Section 9.4) -/

/-! ### The rank-nullity theorem (Section 9.6) -/

/-! ### Corollaries (Section 9.7) -/

end F4
```

コメント `/-! ... -/` はモジュールのドキュメントであり、Lean のドキュメント ツールでは見出しとして表示されます。各定義と定理には、A1 のステートメントを言葉で繰り返す独自のコメント `/-- ... -/` が付けられます。 math3-lean では、第 11 章で説明されているように、それぞれに本のラベルが付いています。この章の各セクションでは、ファイルのその部分を示します。各部分も `import Mathlib` を先頭にして独自にコンパイルされるため、`variable` 行が繰り返されます。

::: check chk:fla-plan
1. チェッカーは形式化のどの欠陥を見つけることができ、どの欠陥を見つけることができないのでしょうか?
2. A1は、@thm:rank-nullity-mapsと@prop:kernel-injectiveから@cor:injective-iff-surjectiveを証明します。これは @fig:fla-opening でどの矢印を示しますか?
3. 階数帰無定理のステートメントには `[FiniteDimensional K V]` が必要ですが、`[FiniteDimensional K W]` は必要ないのはなぜですか?
:::
