---
title: リーンのカテゴリ
---

このセクションでは、Mathlib のクラス `Category`、その表記法、およびその 2 つのユニバース レベルを読み取ります。次に、Leanに 4 つのカテゴリ (型のカテゴリ、予約注文のカテゴリ、モノイドのカテゴリ、およびその逆のカテゴリ) が与えられます。

## クラス`Category`

Mathlib は圏理論を名前空間 `CategoryTheory` に保持しており、この章の各Lean行は `open CategoryTheory Opposite` の後に始まります。以下は、ファイル `Mathlib/CategoryTheory/Category/Basic.lean` のカテゴリのクラスです (コメントなし)。

```lean
class Category (obj : Type u) : Type max u (v + 1) extends CategoryStruct.{v} obj where
  id_comp : ∀ {X Y : obj} (f : X ⟶ Y), 𝟙 X ≫ f = f := by cat_disch
  comp_id : ∀ {X Y : obj} (f : X ⟶ Y), f ≫ 𝟙 Y = f := by cat_disch
  assoc : ∀ {W X Y Z : obj} (f : W ⟶ X) (g : X ⟶ Y) (h : Y ⟶ Z), (f ≫ g) ≫ h = f ≫ g ≫ h := by
    cat_disch
```

構造体 `CategoryStruct` は、射、恒等式、合成などのデータを保持します。このクラスは 3 つの公理を追加します。

::: definition def:ctml-category (Mathlib のカテゴリ)
`C : Type u` を型とします。 Mathlib の `C` の [[category|category]] は、クラス `Category.{v} C` のインスタンスです。これは、すべてのオブジェクト `X` および `Y` の射の型 `X ⟶ Y : Type v` と、恒等性 `𝟙 X : X ⟶ X` を与えます。また、`f : X ⟶ Y` と `g : Y ⟶ Z` の複合 `f ≫ g : X ⟶ Z` も得られます。公理 `id_comp`、`comp_id`、および `assoc` は、$f \circ 1_X = f$、$1_Y \circ f = f$、および $h \circ (g \circ f) = (h \circ g) \circ f$ を示します。
:::

::: lean def:ctml-category
:::

複合 `f ≫ g` は、本の $g \circ f$ であり、矢印の順序で書かれています (最初に $f$、次に $g$)。前付の表記$f \gg g$です。射の長い矢印 `⟶` は、関数型の矢印 `→` とは異なります。複合 `≫` は右側に関連付けられるため、`f ≫ g ≫ h` は `f ≫ (g ≫ h)` を意味します。各公理にはデフォルトの証明 `by cat_disch`、つまり @sec:ctml-automation の戦術があるため、インスタンスは戦術が公理を証明するときに公理を省略する可能性があります。 @fig:ctml-notation は、ブックの表記を Lean の表記と比較して設定します。

::: figure fig:ctml-notation {fig=f6-ctml-notation width=0.95}
第 1 章から第 6 章までの $12$ 概念について、Mathlib の表記法に対する本の表記法。Leanは、$f$ と $g$ の合成を矢印の順序で `f ≫ g` として書き込みます。オブジェクトでは関手の値を `F.obj X` として書き込み、射では `F.map f` として書き込みます。 Lean の自然変換は関手の範疇の射であるため、射の長い矢があります。
:::

## 宇宙レベル

Leanのタイプは、ユニバース `Type u` および `Type u : Type (u + 1)` (@def:stl-universe-level) に存在します。クラス `Category.{v} C` には、オブジェクト用の `u` と射用の `v` という 2 つの [[universe-level|universe level]] があります: `C : Type u` と `X ⟶ Y : Type v`。 Mathlib では 2 つのケースを挙げています。

- *小さなカテゴリ* には `v = u` があります。`C : Type u` の `SmallCategory C` は、`Category.{u} C` の略語 (`abbrev`) です。
- *大カテゴリ* には、1 ユニバース上のオブジェクトがあります。`C : Type (u + 1)` の `LargeCategory C` は、`Category.{u} C` の略語です。

種類のカテゴリは広いです。そのオブジェクトのタイプは `X : Type u` であるため、オブジェクトのタイプは `Type u` となり、`Type (u + 1)` に存在します。 `X` から `Y` までの射は、`X` から `Y` までの関数であり、これらは `Type u` に存在します。単一のユニバース レベルの場合、Mathlib は各タイプの関数を `Type (u + 1)` にリフトする必要があり、すべての関数がリフトを実行することになります。 2 つのレベルでそれを回避し、Mathlib の定理がすべての `v` と `u` に対して記述されています。 @fig:ctml-universes は、小さいカテゴリ、大きいカテゴリ、射がオブジェクトよりも上位に存在するカテゴリの 3 つのケースを描画します。

::: figure fig:ctml-universes {fig=f6-ctml-universes width=0.95}
`Type u` のオブジェクトと `Type v` の射、3 つのケース。左: プレオーダー $\mathbb{N}$ のカテゴリ。オブジェクトと射は `Type 0`、つまり $u = v = 0$ です。中央: オブジェクト `X : Type 0` と射 `X ⟶ Y : Type 0` を含む型のカテゴリ。オブジェクトのタイプは `Type 0` 自体であり、`Type 1` に存在するため、$u = 1$ と $v = 0$ になります。右: モノイド `M : Type 1` の 1 オブジェクト カテゴリ。そのオブジェクトは `Type 0` で、その射は `Type 1`、つまり $u = 0$ と $v = 1$ です。
:::

## タイプの圏

インスタンス `CategoryTheory.types` により、`Type u` がカテゴリになります。

```lean
example : Category.{u} (Type u) := inferInstance
example : LargeCategory (Type u) := inferInstance
example (X Y : Type u) (f : X → Y) : X ⟶ Y := ↾f
```

`inferInstance` という用語は、戦術 `infer_instance` が行うのと同様に、Leanにインスタンスを見つけるように要求しており、最初の 2 行は同じことを示しています。この本の要点として、型の射 `X ⟶ Y` は関数型 `X → Y` そのものではありません。 `TypeCat.Fun` の周りの構造体 `TypeCat.Hom` で、関数を保持する 1 フィールドの構造体です。 `\upr` と入力された表記 `↾f` は、関数 `f : X → Y` を射に変換し、射 `f : X ⟶ Y` は依然として `f x` として `x : X` に適用されます。 2 つのタイプ間の全単射は `TypeCat.homEquiv : (X ⟶ Y) ≃ (X → Y)` です。このラッパーは、`Type u` を @sec:ctml-bundled のバンドルされたカテゴリのように動作させます。

## プレオーダー、モノイドとその反対

プレオーダーは、2 つのオブジェクト (@ex:cat-preorder-category) の間に射が最大 1 つあるカテゴリです。 Mathlib では、インスタンス `Preorder.smallCategory` は、各事前注文 `α` に小さなカテゴリを与えます。
```lean
Hom U V := ULift (PLift (U ≤ V))
```
命題 `U ≤ V` は `Prop` に存在するため、`PLift` はそれをタイプに変換し、`ULift` はそのタイプを `α` のユニバースに持ち上げます。関数 `homOfLE` と `leOfHom` は、`U ≤ V` の証明と射 `U ⟶ V` の間を渡します。

::: proposition prop:ctml-preorder-thin (予約注文は薄いカテゴリーです)
`α` を予約注文とします。カテゴリ `Preorder.smallCategory α` には、`U ≤ V` と任意の 2 つの射 `U ⟶ V` が等しいとき、射 `U ⟶ V` が存在します。
:::

::: proof
関数 `homOfLE` は `U ≤ V` の証明を射に送信し、`leOfHom` は射を証明に送信します。射は、2 つのラッパー内の `U ≤ V` の証明です。 Lean では命題の 2 つの証明が等しいため、2 つの射は等しく、Mathlib はこれをインスタンス `Preorder.subsingleton_hom` として記録します。
:::

::: lean prop:ctml-preorder-thin
:::

```lean
example (m n : ℕ) (h : m ≤ n) : m ⟶ n := homOfLE h
example (m n : ℕ) (f : m ⟶ n) : m ≤ n := leOfHom f
example (m n : ℕ) (f g : m ⟶ n) : f = g := Subsingleton.elim f g
```

この命題は、`≤` を持つ自然数、`⊆` を持つ型の集合 `Set X`、および $n$ より下の数である `Fin n` に適用されます。 @sec:ctml-project のプロジェクトは `Fin 4` と `Fin 8` を使用します。

モノイド $M$ は、1 つのオブジェクト (@ex:cat-monoid-category) を持つカテゴリ $\mathsf{B}M$ です。 Mathlib では、オブジェクト `SingleObj.star M` と射として $M$ の要素を使用して、これを `SingleObj M` と呼びます。補題 `SingleObj.comp_as_mul` は、Leanの順序で `f ≫ g = g * f`、本の規則 $g \circ f = gf$ を示します。タイプ `SingleObj M` には 1 つの要素があるため、そのオブジェクトは `Type 0` に存在し、射は $M$ のユニバースに存在します。加法モノイド $\mathbb{N}$ の場合、`SingleObj` は積 `*` を使用するため、Leanは `SingleObj (Multiplicative ℕ)` と書き込みます。さらに 2 つのインスタンスは、マップ `X → X` の循環群 `Multiplicative (ZMod 3)` とモノイド `Function.End X` です。

反対のカテゴリ $\mathcal{C}^{\mathrm{op}}$ (@def:cat-opposite) は `Cᵒᵖ` です。そのオブジェクトは `C` のオブジェクトのコピーです。構造体 `Opposite C` はオブジェクト `X` を `op X` としてラップし、`unop` はそれをアンラップします。射 `f : X ⟶ Y` は `f.op : op Y ⟶ op X` を与えます。

```lean
example (C : Type u) [Category.{v} C] (X : C) : unop (op X) = X := rfl
example (C : Type u) [Category.{v} C] {X Y : C} (f : X ⟶ Y) : op Y ⟶ op X := f.op
```

証明 `rfl` は、定義上、両側が等しいことを意味します。逆の反対はコピーのコピーです。`op (op X)` は `C` のオブジェクトではなく、`Cᵒᵖᵒᵖ` のオブジェクトです。関手 `opOp C : C ⥤ Cᵒᵖᵒᵖ` と等価性 `opOpEquivalence C` は 2 つのカテゴリを関連付けます。

::: check chk:ctml-categories
1. `Category.{2, 3} C` の物体と射はどの宇宙に存在しますか?
2. Lean の表記法で $k \circ (h \circ g)$ を括弧の数を最小限にして書きます。
3. 予約注文 $\mathbb{N}$ のカテゴリの `f : (3 : ℕ) ⟶ 5` について、`leOfHom f` は何を証明しますか?
:::
