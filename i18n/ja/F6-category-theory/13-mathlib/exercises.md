---
title: 演習
---

::: exercise exr:ctml-assoc-check {level=1}
コマンド `#check @Category.assoc` は出力します。
```lean
@Category.assoc : ∀ {obj : Type u_2} [self : Category.{u_1, u_2} obj] {W X Y Z : obj}
  (f : W ⟶ X) (g : X ⟶ Y) (h : Y ⟶ Z), (f ≫ g) ≫ h = f ≫ g ≫ h
```
暗黙的な引数、インスタンス引数、および明示的な引数に名前を付けます。どの宇宙レベルが物体に属し、どの宇宙レベルが射に属するのでしょうか?本の表記にある方程式を$\circ$と書きます。
:::

::: exercise exr:ctml-preorder-instance {level=1}
予約注文 `Fin 3` のカテゴリで、射をリストし、それらを数えます。射 `(0 : Fin 3) ⟶ 2` を `homOfLE` で書きます。 `(2 : Fin 3) ⟶ 0` 型に要素がない理由を `leOfHom` で説明してください。 $\subseteq$ の順序で $2$ 要素を含むセットのサブセットに対しても同じカウントを実行します。
:::

::: exercise exr:ctml-op-op {level=1}
`C` のオブジェクト `X` について、方程式 `op (op X) = X` がLeanでは適切に型付けされたステートメントですらない理由を説明してください。 `opOp C` と `opOpEquivalence C` は代わりに何を与えますか?予約注文 `α` の場合、`αᵒᵖ` の射を記述します。
:::

::: exercise exr:ctml-forget-grp {level=1}
`G = GrpCat.of (Multiplicative (ZMod 4))` と `H = GrpCat.of (Multiplicative (ZMod 2))` とし、`f : G ⟶ H` を @fig:ctml-bundled の $2$ を法とするリダクションとします。 `(forget GrpCat).obj G` と `(forget GrpCat).map f` について説明します。 `forget GrpCat` が忠実であることを示し、射の画像ではない 2 つのキャリア間の関数を与えます。
:::

::: exercise exr:ctml-double-direct {level=2}
関手 `ℕ ⥤ ℕ` を `obj n := 2 * n` で直接定義し、フィールド `obj` および `map` を使用し、`Monotone.functor` を使用しません。 `map` には `leOfHom`、`homOfLE`、`omega` を使用し、フィールド `map_id` と `map_comp` が省略される理由を説明します。
:::

::: exercise exr:ctml-iso-epi {level=2}
Lean で同型写像が準同型写像であることを証明します。 Mathlib では、`Epi f` は `left_cancellation : ∀ g h, f ≫ g = f ≫ h → g = h` フィールドを持つクラスです。 `inv f` という用語は、インスタンス `[IsIso f]` がある場合の `f` の逆になります。

```lean
example {C : Type*} [Category C] {X Y : C} (f : X ⟶ Y) [IsIso f] : Epi f := by
  sorry
```
:::

::: exercise exr:ctml-const-nat {level=2}
`constNat f J` を、`X` と `Y` の定数関手間の @sec:ctml-automation の自然変換とします。 `constNat (𝟙 X) J = 𝟙 _` と `constNat (f ≫ g) J = constNat f J ≫ constNat g J` を表示します。 `X ↦ (Functor.const J).obj X` が `C` から `J ⥤ C` への関手であると推測し、Mathlib でその関手を見つけます。
:::

::: exercise exr:ctml-map-comp {level=2}
複合関手が複合値、つまり `(F ⋙ G).map (f ≫ g) = (F ⋙ G).map f ≫ (F ⋙ G).map g` を保持することを証明します。 `simp only` は、2 つの補題 `Functor.comp_map` および `Functor.map_comp` とともにのみ使用してください。同じ証明を本の表記に書きなさい。
:::

::: exercise exr:ctml-reassoc-read {level=2}
コマンド `#check @NatTrans.naturality_assoc` は、`h : G.obj Y ⟶ Z` のステートメント `F.map f ≫ self.app Y ≫ h = self.app X ≫ G.map f ≫ h` を出力します。 `NatTrans.naturality` から手動で導出し、単純な自然性正方形を使用できない場所で `simp` が使用できる理由を述べてください。 $W$ のすべての $4$ 要素で @fig:ctml-reassoc の `square_assoc` を確認します。
:::

::: exercise exr:ctml-floor {level=3}
包含 $\mathbb{Z} \to \mathbb{Q}$ とフロア $\mathbb{Q} \to \mathbb{Z}$ について @thm:ctml-galois-adjunction を証明します。付属語 `(Int.gc_coe_floor (α := ℚ)).adjunction` の単位と個数を説明し、どちらが同型であるかを答えてください。床も包含物の左随伴物ですか?
:::

::: exercise exr:ctml-product-types {level=3}
`X Y : Type u` にしましょう。関手 `pair X Y` のセクションを記述し、`(Types.limitCone (pair X Y)).pt` と `X × Y` の間の全単射を構築します。全射では、頂点 `W` と脚 `a : W ⟶ X` および `b : W ⟶ Y` を持つ円錐の脚と円錐の揚力は何ですか?
:::

::: exercise exr:ctml-right-triangle {level=3}
書籍の表記とLeanで、グループ `G` の `GrpCat.adj` の直角三角形の正体を述べます。要素 $g \in G$ の両側を計算します。 `G` のキャリアのユニットは、$g$ をセット $G$ 上のフリー グループのジェネレーター $g$ に送信し、カウントユニットは $G$ でワードを乗算します。次に、フィールド `right_triangle_components` を使用して、Leanでの同一性を証明します。
:::

::: exercise exr:ctml-terminal-iso {level=3}
`h : IsTerminal T` と `h' : IsTerminal T'` とします。同型写像 `T ≅ T'` を `IsTerminal.uniqueUpToIso` で書き、それが唯一の同型写像であることを `IsTerminal.hom_ext` で証明します。 `Type u` では、2 つの終端オブジェクトとそれらの間の同型を与えます。
:::

::: exercise exr:ctml-yoneda {level=3}
プリシーフ `F = yoneda.obj X'` に対する `yonedaEquiv` をもつ米田補題を述べ、全単射が自然変換 `η` を射 `η.app (op X) (𝟙 X) : X ⟶ X'` に送信することを示します。予約注文 `Fin 3` のカテゴリの場合、`X = 1` および `X' = 2` は両側でカウントします。
:::

::: exercise exr:ctml-design {level=4 source=mathlib2020}
Mathlib の論文では、群がそのキャリアを備えた 1 つの構造である場合、群の定義を *バンドル* と呼んでいます。 `Group G` のように、キャリアとオペレーションの両方がパラメーターである場合は *アンバンドル*、キャリアのみがパラメーターである場合は *セミバンドル* と呼ばれます。インスタンス `[Group G]`、オブジェクト `G : GrpCat`、射型 `G →* H` をこれらの用語で分類します。バンドルされたマップの複合体は、それが準同型射であることを証明するための型クラス検索を必要とせず、マップの型が構造を保持できるため、この論文はバンドル射型を好みます。両方の理由を `GrpCat` と `ModuleCat R` の線形マップ `M →ₗ[R] N` で説明します。 `GrpCat` のオブジェクトを完全にバンドルする必要があるのはなぜですか?
:::

::: exercise exr:ctml-gaft {level=4 source=mathlib2026}
ファイル `Adjunction/AdjointFunctorTheorems.lean` 内の `isRightAdjoint_of_preservesLimits_of_solutionSetCondition` の証明を @thm:aft-general の証明と照らし合わせて読み取ります。この本の証明の各ステップを Mathlib の名前と照合します。証明に `LocallySmall.{w} D` が必要な理由と、本書で名前を付けずに同じ仮説が使用されている箇所を説明してください。
:::

::: exercise exr:ctml-compute {level=2 compute=true}
@sec:ctml-library のスクリプトのルートを `Mathlib/CategoryTheory/Limits` に変更し、その先頭と各サブフォルダー内の Lean ファイルの数を出力します。最も大きい 3 つのサブフォルダーはどれですか。また、その数を合計すると、$214$ ファイルと @fig:ctml-folders の合計になりますか? @sec:ctml-bundled のバンドルされたカテゴリを保持する `Mathlib/Algebra/Category` についても繰り返します。 Mathlib の新しいバージョンでは、数値が異なります。
:::

::: exercise exr:ctml-lean {level=2 lean=true}
$n \mapsto 2n$ が単調である証明から、`Monotone.functor` によって `obj n = 2 * n` を使用した関手 `ℕ ⥤ ℕ` を構築し、$3$ を $6$ に送信することを確認します。

```lean
import Mathlib.CategoryTheory.Category.Preorder
open CategoryTheory

def double : ℕ ⥤ ℕ := Monotone.functor (f := fun n : ℕ => 2 * n) (by sorry)

example : double.obj 3 = 6 := rfl
```
:::

::: lean exr:ctml-lean
:::

## それについて話してください

- Leanは、本の $g \circ f$ を `f ≫ g` と書きます。長い図の追跡ではどちらの順序が読みやすいでしょうか。また、引数に適用される関手を含む数式ではどちらの順序が読みやすいでしょうか?
- 命題`HasLimit F`とデータ`IsLimit t`は「限界がある」「これが限界だ」と言っています。第 5 章の定理のうち、最初の定理のみが必要な定理と、2 番目の定理が必要な定理を見つけてください。
- 小さなプロジェクト: マップ `Fin 3 → Fin 2` に沿って、イメージとプリイメージによって指定された `Fin 3` のサブセットと `Fin 2` のサブセット間の付加を構築します。 `Monotone.functor` と `GaloisConnection.adjunction` を使用して、三角形の同一性を確認します。
