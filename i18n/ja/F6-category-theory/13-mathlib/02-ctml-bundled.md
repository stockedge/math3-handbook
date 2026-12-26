---
title: Bundled categories
---

このセクションでは、Mathlib でグループ、リング、モジュール、スペースのカテゴリを構築します。各オブジェクトは型をその構造とともにパックし、各射は準同型をラップします。次に、このセクションでは、プルーフにラッピングにかかる​​費用が表示されます。

## Bundled objects

Mathlib のほとんどは、群に関する事実を *半バンドル* 形式 (インスタンス `[Group G]` を持つ型 `G`、および準同型 `φ : G →* H`) で記述します。カテゴリのオブジェクトは 1 つのタイプの用語であるため、グループのカテゴリには用語がグループである 1 つのタイプが必要です。 Mathlib は各グループを構造体にパックします。

```lean
structure GrpCat : Type (u + 1) where
  (carrier : Type u)
  [str : Group carrier]

structure GrpCat.Hom (A B : GrpCat.{u}) where
  hom' : A →* B
```

`str` を囲む角括弧はグループ構造をインスタンスにするため、Lean はそれを自分で見つけます。オブジェクト `G : GrpCat` は型とそのキャリアとして使用され、`GrpCat.of M` は型 `M` をインスタンス `[Group M]` にパックします。射 `f : G ⟶ H` は 1 つのフィールドを持つ構造体です。関数 `f.hom` は準同型 `G →* H` を与え、`GrpCat.ofHom φ` は準同型 `φ : M →* N` を射 `GrpCat.of M ⟶ GrpCat.of N` としてラップします。

::: definition def:ctml-bundled (同梱カテゴリー)
準同型を伴う、群、リング、位相空間などの型上の構造のクラスが与えられるとします。クラスの **バンドル カテゴリ** には、型をクラスのインスタンスにパックする構造がオブジェクトとして含まれ、射としてクラスの 1 つの準同型をラップする構造が含まれます。
:::

::: lean def:ctml-bundled
:::

型 `GrpCat.{u}` は `Type (u + 1)` に存在し、その射は `Type u` に存在するため、`GrpCat` は `Type u` と同様に大きなカテゴリになります。 Mathlib には、クラス `c` に対して、タイプ `α` とインスタンス `str : c α` を持つ一般構造 `Bundled c` もあります。このセクションのカテゴリはそのパターンを繰り返しており、それぞれが独自の構造を持っています。 @fig:ctml-bundled は、`GrpCat` のオブジェクトと射を描画します。

::: figure fig:ctml-bundled {fig=f6-ctml-bundled width=0.95}
同梱カテゴリ`GrpCat`。左: オブジェクト `GrpCat.of (Multiplicative (ZMod 4))`。$4$ を法とする $4$ 残基の型とその上の `Group` のインスタンスを保持する構造体。右: それから `GrpCat.of (Multiplicative (ZMod 2))` への射、$2$ を法とする準同型射を保持する構造。準同型は剰余 $0, 1, 2, 3$ を $0, 1, 0, 1$ に送信し、すべての $16$ ペアの演算を尊重します。
:::

同じパターンで第 1 章と第 2 章のカテゴリが与えられます。

|圏 |オブジェクト |射の場 |
| --- | --- | --- |
| `GrpCat` |グループ | `hom' : A →* B` |
| `AddCommGrpCat` | `+` で書かれたアーベル群 | |
| `RingCat` |リング | `hom' : R →+* S` |
| `ModuleCat R` |リング上のモジュール `R` | |
| `TopCat` |位相空間 | `hom' : C(X, Y)` |

したがって、アーベル群は圏 `AddCommGrpCat`、環 `RingCat`、空間 `TopCat` を形成し、空間の準同型写像として連続写像 `C(X, Y)` を持ちます。以下はフィールド `hom'` から読み取られた 3 つの事実です。

```lean
example (G H : GrpCat) (f : G ⟶ H) : G →* H := f.hom
example (R S : RingCat) (f : R ⟶ S) : R →+* S := f.hom
example (X Y : TopCat) (f : X ⟶ Y) : Continuous f := f.hom.continuous
```

## 具体的な圏と忘れっぽい関手

これらのカテゴリはそれぞれ [[具象カテゴリ|具象カテゴリ]] (@def:fnt-concrete) です。そのオブジェクトには要素があり、その射は関数です。 Mathlib はこれをクラスごとに記録します。

```lean
class ConcreteCategory (C : Type u) [Category.{v} C]
    (FC : outParam <| C → C → Type*) {CC : outParam <| C → Type w}
    [outParam <| ∀ X Y, FunLike (FC X Y) (CC X) (CC Y)] where
  (hom : ∀ {X Y}, (X ⟶ Y) → FC X Y)
  (ofHom : ∀ {X Y}, FC X Y → (X ⟶ Y))
```

ここでカットされたクラスの残りの部分は、`hom` と `ofHom` が相互に逆であり、`hom` が関数の恒等と複合に恒等と複合を送信することを示しています。ここで、`FC X Y` は準同型のタイプ、`X →* Y` はグループ、`FunLike` は準同型が要素に適用されることを示しています。インスタンス `ConcreteCategory GrpCat (· →* ·)` は、`hom f` を `f.hom` とします。 [[forgetful-functor|forgetful functor]] は、すべての具象カテゴリに対する 1 つの定義になります。

```lean
abbrev forget : C ⥤ Type w where
  obj X := ToType X
  map f := ↾f
```

オブジェクト `ToType X` は `X` の要素の型であり、射 `↾f` は `f` の関数です。したがって、`forget GrpCat : GrpCat ⥤ Type u` はグループをそのキャリアに送信し、射をその関数に送信します。同じ定義により、`forget RingCat` と `forget TopCat` が得られます。

## 包装紙の費用

群の射 `f : G ⟶ H` と `x y : G` の場合、式 `f x` は 3 つの層を通過します。群 `G` はそのキャリアを表し、`f` は準同型 `f.hom` を表し、準同型はその関数を表します。 Lean は 3 つの変換を単独で挿入し、次の行で `f` が製品を尊重していることを確認します。

```lean
example (G H : GrpCat) (f : G ⟶ H) (x y : G) : f (x * y) = f x * f y := by simp
example (G H : GrpCat) (f : G ⟶ H) (x y : G) : f (x * y) = f x * f y := map_mul f.hom x y
example (G H : GrpCat) (f : G ⟶ H) (x : G) : (forget GrpCat).map f x = f x := rfl
```

戦術 `simp` は変換を展開し、補題 `map_mul` を使用します。 `map_mul` は `GrpCat` の射に関するものではなく、準同型写像に関する補題であるため、2 番目の証明では `f.hom` 自体の名前が付けられます。 3 行目は、忘却関手は何も変更せず、同じ関数を返すことを示しています。コストは、バンドルされていないライブラリの補題がカテゴリの射と一致するときに表示されます。証明は `f.hom` を通過するか、`simp` に依存して行われる必要があります。同じ理由で、複合 `f ≫ g` は、フィールド `ConcreteCategory.comp_apply` から証明された `simp` 補題 `comp_apply` によって `(f ≫ g) x = g (f x)` として適用されます。

::: check chk:ctml-bundled
1. `GrpCat.{2}` のタイプは何ですか?また、その射はどの宇宙に存在しますか?
2. `RingCat` の `f : R ⟶ S` の場合、`f.hom` の型は何ですか?
3. リング `R` の場合、`(forget RingCat).obj (RingCat.of R)` は何を与えますか?
:::
