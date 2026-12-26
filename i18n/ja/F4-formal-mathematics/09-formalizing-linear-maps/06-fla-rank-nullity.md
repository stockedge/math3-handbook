---
title: 階数帰無定理
---

このセクションでは、A1、第 6 章の中心定理を 2 回証明します。最初の証明は、A1 の証明に段階的に続きます。 2 番目の証明は、A2、第 2 章の商スペースを使用し、5 行あります。最後に両方を Mathlib の定理と比較します。

::: theorem thm:fla-rank-nullity (Rank-nullity, formal) {lean="none: the theorem rank_nullity of this chapter, below"}
有限次元のベクトル空間 `V` および各 `T : V →ₗ[K] W`、`finrank K V = finrank K (LinearMap.ker T) + finrank K (LinearMap.range T)` の場合。 @thm:rank-nullity-maps を形式化します。
:::

## A1 の証明、ステップバイステップ

A1 の証明は 3 つの部分から構成されます。新しいベクトル $\mathbf{v}_1, \dots, \mathbf{v}_r$ によって、カーネルの基底 $\mathbf{k}_1, \dots, \mathbf{k}_q$ を $V$ の基底に拡張します。 $T\mathbf{v}_1, \dots, T\mathbf{v}_r$ が画像全体に広がっていることがわかります。それは彼らが独立していることを示しています。次に、それらは画像の基礎となるため、$\dim \operatorname{im} T = r$ と $\dim V = q + r$ になります。

セクション 9.5 では、新しいベクトルを、そのベクトルがまたがる部分空間 $C$ に置き換えました。 A1 の 3 つの部分は、インデックスのない $C$ に関するステートメントになります。

- 拡張子: $C$ はカーネルを補完するもので、$\dim \ker T + \dim C = \dim V$ です。
- 画像は画像全体に広がります。$T$ は、$C$ を $T$ の画像にマッピングします。
- 画像は独立しています。$T$ は $C$ に対して単射的です。

最後の 2 つの部分では、$C$ に限定された $T$ は、画像上への $C$ の全単射であると述べています。したがって、$C$ と画像は同じ次元を持ち、定理が続きます。 @fig:fla-images-basis は、セクション 9.3 のマップ `T3` についてこれを示します。これは、各ステップに 1 つの `have` を使用したLeanでの証明です。

::: figure fig:fla-images-basis {fig=f4-fla-images-basis width=1.0}
マップ `T3` は補数 $C$ に限定されます。左: $\mathbb{R}^3$ とカーネル、プレーン、および $C$ から $\mathbf{v}_1 = (1, 0, 0)$ の行。右: $\mathbb{R}^2$ と画像、$T\mathbf{v}_1 = (1, 2)$ を通る線。飛行機は$\mathbf{0}$に行きます。線 $C$ は画像上にあり、$C$ の 2 つの点が同じ点に向かうことはありません。つまり、$\dim C = \dim \operatorname{im} T = 1$、および$3 = 2 + 1$です。
:::

```lean
open Module

variable {K V W : Type*} [Field K] [AddCommGroup V] [Module K V]
  [AddCommGroup W] [Module K W]

namespace F4

theorem rank_nullity [FiniteDimensional K V] (T : V →ₗ[K] W) :
    finrank K V = finrank K (LinearMap.ker T) + finrank K (LinearMap.range T) := by
  -- extend a basis of the kernel: the new vectors span a complement `C`
  obtain ⟨C, hC⟩ := Submodule.exists_isCompl (LinearMap.ker T)
  have hdim : finrank K (LinearMap.ker T) + finrank K C = finrank K V :=
    Submodule.finrank_add_eq_of_isCompl hC
  -- the images of the new vectors span the image
  have hspan : C.map T = LinearMap.range T := by
    apply le_antisymm
    · exact LinearMap.map_le_range
    · rintro w ⟨v, rfl⟩
      have hv : v ∈ LinearMap.ker T ⊔ C := by
        rw [hC.sup_eq_top]
        exact Submodule.mem_top
      obtain ⟨k, hk, c, hc, rfl⟩ := Submodule.mem_sup.mp hv
      refine ⟨c, hc, ?_⟩
      rw [map_add, LinearMap.mem_ker.mp hk, zero_add]
  -- the images of the new vectors are independent
  have hinj : Function.Injective (T.domRestrict C) := by
    rw [← LinearMap.ker_eq_bot, LinearMap.ker_eq_bot']
    intro c hc
    have h2 : (c : V) ∈ LinearMap.ker T ⊓ C := ⟨hc, c.2⟩
    rw [hC.inf_eq_bot] at h2
    exact Subtype.ext ((Submodule.mem_bot K).mp h2)
  -- so `C` and the image have the same dimension
  have hCdim : finrank K C = finrank K (LinearMap.range T) := by
    rw [← hspan, ← LinearMap.range_domRestrict]
    exact (LinearMap.finrank_range_of_inj hinj).symm
  omega
```

A1 に対する手順を読みます。

*拡張子* `Submodule.exists_isCompl` は `C` と証明 `hC : IsCompl (LinearMap.ker T) C` を与えます。セクション 9.5 の補題は、`hC` をカウント `hdim` に変換します。

*画像はまたがっています。* 目標 `C.map T = LinearMap.range T` は、`T` の下にある `C` の画像が `T` の画像であることを示しています。含まれるものの 1 つは補題 `LinearMap.map_le_range` です。もう一方については、値 `T v` を採用します。カーネルと `C` は合わせて `V` にまたがるため、補題 `Submodule.mem_sup` は、`v` を、カーネル内の `k` と `C` 内の `c` を持つ `k + c` として書き込みます。次に`T v = T k + T c = T c`。これは A1 の計算で、$T\mathbf{v} = \sum a_i T\mathbf{k}_i + \sum b_j T\mathbf{v}_j = \sum b_j T\mathbf{v}_j$ です。

※画像は独立しています。※ マップ `T.domRestrict C` は、`T` のドメインを `C` に切り詰めたものです。セクション 9.3 では、カーネルが 0 の場合、マップは単射的であることを示し、`LinearMap.ker_eq_bot'` は要素を使用してカーネル条件を示します。したがって、`c` を `C` と `T c = 0` で計算します。次に、`c` はカーネルと `C` にあり、それらの出会いは `⊥` と `hC`、つまり `c = 0` です。これは A1 の議論です。カーネル内の $\sum b_j \mathbf{v}_j$ の組み合わせは $\mathbf{k}_i$ の組み合わせでもあり、独立性によりすべての $b_j = 0$ が強制法されます。

*カウント。* 単射写像は、`LinearMap.finrank_range_of_inj` によってそのドメインの次元を維持します。 `T.domRestrict C` の範囲は、`LinearMap.range_domRestrict` による `C.map T` であり、`hspan` による `T` のイメージです。最後に、`omega` は、自然数の 2 つの方程式 `hdim` と `hCdim` を結合します。

@fig:fla-proof-outline は証明の構造をツリーとして示します。証明には約 20 行があり、A1 の証明とほぼ同じ長さです。 A1 の各行は、ベクトルのリストの代わりに部分空間という 1 つの視点の変更により、Leanでは 1 つまたは 2 つのステップになりました。

::: figure fig:fla-proof-outline {fig=f4-fla-proof-outline width=1.0}
`rank_nullity`が木である証。根こそが目標です。最後のステップ `omega` は、2 つのカウント `hdim` と `hCdim` を使用します。カウント `hCdim` は、`hspan` (イメージがまたがる) と `hinj` (イメージが独立している) に基づいています。各ノードは、そのステップが使用する Mathlib の補題に名前を付けます。色は A1 のプルーフの 3 つの部分と一致します。
:::

セクション 3.7 で説明したように、証明にはカーネルの 3 つの公理が使用されます。公理 `Classical.choice` は補数から来ています。Mathlib はそれを構築するための基礎を選択します。

```lean
#print axioms rank_nullity
```

```text
'F4.rank_nullity' depends on axioms: [propext, Classical.choice, Quot.sound]
```

## 商を使った証明

A2、第 2 章は、部分空間による空間の商空間 $V/U$ を構築し、それに関する 2 つの事実を証明します。 1 つ目は @thm:quo-dimension、寸法式 $\dim V/U + \dim U = \dim V$ です。 2 番目は @thm:quo-first-isomorphism、最初の同型定理です。$V/\ker T$ は $T$ の画像と同型です。これら 2 つの事実により、ランクヌルリティ定理は短い計算であり、@fig:fla-quotient-proof はそのアイデアを示しています。

::: figure fig:fla-quotient-proof {fig=f4-fla-quotient-proof width=1.0}
商を使った証明。左: $V$、剰余類 $\mathbf{v} + \ker T$ に切り込み、平面はカーネルに平行です。中央: 商 $V \mathbin{/} \ker T$、剰余類ごとに 1 点。右: $T$ の画像。商マップは各平面を点に送信し、`LinearMap.quotKerEquivRange T` は商の点を 1 対 1 で画像上に送信します。
:::

```lean
theorem rank_nullity' [FiniteDimensional K V] (T : V →ₗ[K] W) :
    finrank K V = finrank K (LinearMap.ker T) + finrank K (LinearMap.range T) := by
  have h1 := Submodule.finrank_quotient_add_finrank (LinearMap.ker T)
  have h2 := LinearEquiv.finrank_eq (LinearMap.quotKerEquivRange T)
  omega

end F4
```

仮説 `h1` は部分空間 `LinearMap.ker T` の次元公式であり、`h2` は同型空間は同じ次元を持つと述べています。 Mathlib は、セクション 8.6 の商タイプを使用して、商を `V ⧸ LinearMap.ker T` として書き込みます。戦術 `omega` は、2 つの方程式と目標を 3 つの未知の自然数の一次方程式とみなして、それらを解きます。

短い証明は無料ではありません。これは作業を A2 の 2 つの定理に移し、A2 も A1 と同様に基底の拡張によって次元公式を証明します。証明の長さは、その下のライブラリによって異なります。形式化ではライブラリを念頭に置いて証明が選択され、ライブラリに基底があるが商がない場合、A1 の証明が正しい証明となります。

## Mathlibの定理

Mathlib には `LinearMap.finrank_range_add_finrank_ker` という名前の定理があります。

```lean
#check @LinearMap.finrank_range_add_finrank_ker
```

```text
@LinearMap.finrank_range_add_finrank_ker : ∀ {K : Type u_4} {V : Type u_5} [inst : Ring K] [HasRankNullity.{u_5, u_4} K]
  [StrongRankCondition K] [inst_3 : AddCommGroup V] [inst_4 : Module K V] {V₂ : Type u_6} [inst_5 : AddCommGroup V₂]
  [inst_6 : Module K V₂] [Module.Finite K V] (f : V →ₗ[K] V₂), finrank K ↥f.range + finrank K ↥f.ker = finrank K V
```

3 つの違いが際立っています。合計には順序が異なり、順位が 1 番目であり、方程式には逆の方向があります。スカラーに関する仮説はより弱く、クラス `HasRankNullity` および `StrongRankCondition` を持つリングは、各フィールドおよび他のいくつかのリングに当てはまります。そして、有限次元はクラス `Module.Finite` であり、フィールドの `FiniteDimensional` と同じです。したがって、`omega` または `add_comm` は Mathlib の定理を私たちの定理に変え、Mathlib の定理はより多くの場合をカバーします。書籍の記述が Mathlib の一般的な形式を持つ場合、第 11 章のスタイルでの Mathlib との結びつきは、その形式を指します。

::: check chk:fla-rank-nullity
1. 最初の証明では、ベクトル $T\mathbf{v}_j$ が画像全体にわたるという A1 の主張に対応する `have` はどれですか?
2. `rintro w ⟨v, rfl⟩` が目標 `LinearMap.range T ≤ C.map T` に取り組むのはなぜですか?
3. 最初の証明で、`omega` は `finrank K C` について何を知っていますか?なぜそれで十分なのでしょうか?
:::
