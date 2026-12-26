---
title: 結果とファイル全体
---

階数帰無定理を理解すれば、A1 の帰結は短くなります。このセクションでは、そのうちの 2 つと、等しい次元の空間は同型であるという定理を証明します。次に、ファイル全体を調べます。ファイルの長さはどれくらいか、長さはどこまでか、本に結び付けるのにどれくらいかかるかなどを調べます。

このセクションは独自にコンパイルされるため、セクション 9.6 の階数帰無定理の 5 行の証明を繰り返します。この章のファイルには、この定理がすでに存在します。

```lean
open Module

variable {K V W : Type*} [Field K] [AddCommGroup V] [Module K V]
  [AddCommGroup W] [Module K W]

namespace F4

theorem rank_nullity [FiniteDimensional K V] (T : V →ₗ[K] W) :
    finrank K V = finrank K (LinearMap.ker T) + finrank K (LinearMap.range T) := by
  have h1 := Submodule.finrank_quotient_add_finrank (LinearMap.ker T)
  have h2 := LinearEquiv.finrank_eq (LinearMap.quotKerEquivRange T)
  omega
```

## 単射は全射です

::: corollary cor:fla-injective-iff-surjective (Injective is surjective, formal) {lean="none: the theorem injective_iff_surjective of this chapter, below"}
`V` と `W` が有限次元で、`finrank K V = finrank K W` である場合、各 `T : V →ₗ[K] W` は全射であるときは正確に単射になります。 @cor:injective-iff-surjective を形式化します。
:::

```lean
theorem injective_iff_surjective [FiniteDimensional K V] [FiniteDimensional K W]
    (T : V →ₗ[K] W) (hd : finrank K V = finrank K W) :
    Function.Injective T ↔ Function.Surjective T := by
  have h := rank_nullity T
  rw [← LinearMap.ker_eq_bot, ← LinearMap.range_eq_top]
  constructor
  · intro hk
    rw [hk, finrank_bot] at h
    exact Submodule.eq_top_of_finrank_eq (by omega)
  · intro hr
    rw [hr, finrank_top] at h
    exact Submodule.finrank_eq_zero.mp (by omega)
```

最初の `rw` は、セクション 9.3 の補題と全射写像のパートナーを使用して、目標を `LinearMap.ker T = ⊥ ↔ LinearMap.range T = ⊤` に変更します。次に、A1 の証明が続きます。カーネルがゼロの場合、方程式 `h` は、画像の次元が `W` の次元である `V` であることを示します。完全な次元を持つ部分空間は、`Submodule.eq_top_of_finrank_eq` による全空間です。画像が空間全体である場合、`h` は、カーネルの次元が 0 であると言い、したがって、`Submodule.finrank_eq_zero` により、それはゼロ部分空間になります。どちらの場合も、`omega` は補題が求める次元の方程式を証明します。

## 同型空間

A1 は全単射線形写像を同型写像と呼びます。 Mathlib は、セクション 8.3 で `Equiv` が全単射をパックするのと同様に、そのようなマップをその逆マップとともに線形等価 `V ≃ₗ[K] W` としてパックします。 2 つの空間が同型であるというステートメントは `Nonempty (V ≃ₗ[K] W)` です。つまり、少なくとも 1 つの線形等価性が存在します。

::: theorem thm:fla-isomorphic-iff-dimension (Isomorphic spaces, formal) {lean="none: the theorem isomorphic_iff_dimension of this chapter, below"}
`V` と `W` が有限次元の場合は、`Nonempty (V ≃ₗ[K] W) ↔ finrank K V = finrank K W` になります。 @thm:isomorphic-iff-dimension を形式化します。
:::

```lean
theorem isomorphic_iff_dimension [FiniteDimensional K V] [FiniteDimensional K W] :
    Nonempty (V ≃ₗ[K] W) ↔ finrank K V = finrank K W := by
  constructor
  · rintro ⟨e⟩
    exact e.finrank_eq
  · intro hd
    let b := Module.finBasis K V
    let c := Module.finBasisOfFinrankEq K W hd.symm
    let T : V →ₗ[K] W := b.constr K c
    have hs : Function.Surjective T := by
      rw [← LinearMap.range_eq_top, eq_top_iff, ← c.span_eq, Submodule.span_le]
      rintro _ ⟨i, rfl⟩
      exact ⟨b i, b.constr_basis K c i⟩
    have hi : Function.Injective T := (injective_iff_surjective T hd).mpr hs
    exact ⟨LinearEquiv.ofBijective T ⟨hi, hs⟩⟩

end F4
```

A1 の証明も同様です。 1 つの方向は補題 `LinearEquiv.finrank_eq` です。つまり、同型写像は次元を維持します。もう一方の場合、A1 は $V$ の塩基 $\mathbf{v}_1, \dots, \mathbf{v}_n$ と $W$ の $\mathbf{w}_1, \dots, \mathbf{w}_n$ を取得します。Leanでは、`Module.finBasis K V` は `Fin (finrank K V)` によってインデックス付けされた `V` の基底であり、次元が等しいため、`Module.finBasisOfFinrankEq` は同じインデックス タイプの `W` の基底を与えます。次に、A1 は、@prop:map-from-basis によって、$T\mathbf{v}_i = \mathbf{w}_i$ の線形マップを取得します。 Mathlib では、このマップは `b.constr K c` で、`b.constr_basis` は `b i` を `c i` に送信すると言います。その画像には各 `c i` が含まれており、`c i` は `W` にわたるため、`T` は全射的です。最後の部分の帰結により、それは単射的となり、`LinearEquiv.ofBijective` はそれを同型写像としてパックします。

## ファイル全体

9.2 節から 9.7 節までが 1 つのファイルになります。 @fig:fla-file-size は、各部分の長さと、形式化する A1 のセクションの長さを比較します。リストには空白行を含まない 244 行のLeanが含まれており、形式化された A1、第 6 章の 5 つのセクションには約 8500 語があります。テキストと比較して最も長い部分はセクション 9.3 で、約 1300 ワードに対して 67 行あります。カーネルとイメージを定義し、それらが部分空間であることを証明し、Mathlib の部分空間として再構築します。セクション 9.2 も同じ理由で長いです。 Mathlib が作業の多くを行うため、セクション 9.4 の行列とこのセクションの結果はテキストに比べて短いです。セクション 9.5 には、Mathlib の第 5 章の A1 の次元理論を引用しているため、その隣に A1 のセクションがありません。

::: figure fig:fla-file-size {fig=f4-fla-file-size width=1.0}
暗いバー: この章のファイルの各部分の長さをLean行単位で示します。ライトバー: A1、第 6 章の、その部分が形式化したセクションの長さ (数百語単位)。セクション 9.5 は、第 6 章のどのセクションも形式化していません。独自の定義を含む部分は、A1 のテキストと比較して長いです。 Mathlib にある部分は短いです。
:::

Mathlib は同じ作業をより少ない行で、より一般的なリングに対して、そして多くのファイルにわたって実行します。`LinearMap.ker` と `LinearMap.range` は `Mathlib/Algebra/Module/Submodule/Ker.lean` と `Range.lean` に存在し、行列は `Mathlib/LinearAlgebra/Matrix/ToLin.lean` に、階数帰無定理は `Mathlib/LinearAlgebra/FiniteDimensional/Lemmas.lean` に存在します。私たちのファイルは読者が独自に開発したものです。ライブラリが隠しているステップを表示するために、Mathlib を意図的に繰り返します。日常業務では、第 6 章の A1 の math3-lean ファイルのように、形式化でライブラリ フォームを直接使用します。

## ファイルを本に結び付ける

正式な声明は、読者が紙の声明からそれを見つけることができる場合にのみ、本の読者にとって役立ちます。この章のファイルでは、各ステートメントブロック内の A1 のラベルに名前を付けます。 math3-lean ライブラリはさらに一歩進んでいます。この本に記載されている各定義と定理には、`@[book "label"]` という属性が付いています (例: `@[book "thm:rank-nullity-maps"]`)。プログラム `lake exe bookexport` は、ステートメント、証明の公理、および証明が完了したかどうかとともに、これらの属性をファイル `book.json` に収集します。この本のビルドはこのファイルを読み取り、同点の各ステートメントの後に Lean マークを付けます。証明で `sorry` またはセクション 3.7 の 3 つ以外の公理を使用すると、ライブラリの `checkaxioms` チェックは失敗します。第 11 章では、これがどのように機能するかを示します。

ファイルを書籍に結び付けるには、各定理に属性を追加し、ファイルを math3-lean に置き、ビルドでチェックさせます。ファイルは意図的に Mathlib を繰り返すため、A1 の関係は、Mathlib 名を使用する math3-lean ファイルの短い形式に残ります。この章のファイルは学習用です。 math3-lean のファイルは書籍用です。

::: check chk:fla-corollaries
1. 「`V` と `W` は同型である」というステートメントが `V ≃ₗ[K] W` ではなく `Nonempty (V ≃ₗ[K] W)` と書かれているのはなぜですか?
2. `isomorphic_iff_dimension` では、証明に `Module.finBasis K W` ではなく `Module.finBasisOfFinrankEq` が必要なのはなぜですか?
3. A1 のテキストと比較してファイルのどの部分が最も長かったですか?またその理由は何ですか?
:::
