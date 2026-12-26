---
title: ファンクター、自然な変換、自動化
---

このセクションでは、Leanで関手と自然変換を記述します。それらの公理は射影方程式であり、Mathlib はそれらのほとんどを自動化して証明します。このセクションでは、それを実行する戦術、それが使用する `simp` 補題、および属性 `reassoc` を示します。

## 関手

[[関数|関数]] (@def:fnt-functor) は構造体です。

```lean
structure Functor (C : Type u₁) [Category.{v₁} C] (D : Type u₂) [Category.{v₂} D] :
    Type max v₁ v₂ u₁ u₂ where
  obj : C → D
  map : ∀ {X Y : C}, (X ⟶ Y) → ((obj X) ⟶ (obj Y))
  map_id : ∀ X : C, map (𝟙 X) = 𝟙 (obj X) := by cat_disch
  map_comp : ∀ {X Y Z : C} (f : X ⟶ Y) (g : Y ⟶ Z), map (f ≫ g) = map f ≫ map g := by cat_disch
```

関手の型は `C ⥤ D` と書かれます。この本の $F(X)$ と $F(f)$ は `F.obj X` と `F.map f` で、複合 $G \circ F$ は再び矢印の順序で `F ⋙ G` になり、`𝟭 C` は恒等関手です。ここに 3 つの関数があります。

1. *オプション* タイプ `Option X` は、`X` に 1 つの新しい要素 `none` を追加し、`Option.map f` は他の要素に `f` を適用します。データのみを指定する必要があります。
「」Lean
def optionF : u を入力 ⥤ u を入力 ここで
obj X := オプション X
マップ f := ↾(オプション.マップ f)
   ```
フィールド `map_id` と `map_comp` は省略されているため、Lean はそれらを `cat_disch` によって証明します。 Mathlib には `ofTypeFunctor Option` と同じ関手があり、その 2 つのフィールドの証明は手作業で書かれます。
2. *後継* マップ $n \mapsto n + 1$ は $\mathbb{N}$ 上で単調なので、予約カテゴリの関手 `ℕ ⥤ ℕ` です。 @sec:ctml-projectは`Monotone.functor`でビルドします。
3. *忘れました。* @sec:ctml-bundled の関手 `forget GrpCat : GrpCat ⥤ Type u` は、グループをそのキャリアに送信します。

## 自然な変化

[[自然変換|自然変換]] (@def:fnt-natural) も構造です。

```lean
structure NatTrans (F G : C ⥤ D) : Type max u₁ v₂ where
  app (X : C) : F.obj X ⟶ G.obj X
  naturality ⦃X Y : C⦄ (f : X ⟶ Y) : F.map f ≫ app Y = app X ≫ G.map f := by cat_disch
```

関手 `C ⥤ D` は圏を形成し、その射 `F ⟶ G` は自然変換です。コンポーネント $\alpha_X$ は `α.app X` です。自然性正方形にはデフォルトの証明 `cat_disch` があるため、見た目に自然である変換にはそのコンポーネントのみが必要です。 `f : X ⟶ Y` を `C` の射とする。定数関手 `(Functor.const J).obj X` および `(Functor.const J).obj Y` は、`J` の各オブジェクトを `X` および `Y` に送信し、各射を恒等式に送信します。射 `f` は、各成分 `f` を持つそれらの間の変換を与えます。

```lean
def constNat {C : Type*} [Category C] {X Y : C} (f : X ⟶ Y) (J : Type*) [Category J] :
    (Functor.const J).obj X ⟶ (Functor.const J).obj Y where
  app _ := f
```

自然性の四角形は `𝟙 X ≫ f = f ≫ 𝟙 Y` と読み、`cat_disch` がそれを証明します。さらに 2 つのインスタンスは、関手のアイデンティティ `𝟙 F` と包含 `X → Option X` で、`𝟭 (Type u)` から `optionF` への変換を形成します。 2 つの自然変換は、そのコンポーネントが等しい場合には等しくなります。関手の圏の射 `F ⟶ G` の場合、属性 `@[ext]` を持つ補題 `NatTrans.ext'` により、これが戦術 `ext` の規則になります。

```lean
example {C D : Type*} [Category C] [Category D] {F G : C ⥤ D} (a b : F ⟶ G)
    (h : ∀ X, a.app X = b.app X) : a = b := by
  ext X
  exact h X
```

## 自動化

戦術 `cat_disch` は圏論の簡単な方程式を証明します。この本のピンでは、デフォルトで `aesop_cat` が実行されます。これは、`simp` と拡張性補題を適用する、圏のルールのセットを備えた戦術 `aesop` による検索です。オプション `mathlib.tactic.category.grind` がオンの場合、代わりに戦術 `grind` が実行され、Mathlib の $9$ ファイルはそのオプションをオンにします。 Mathlib の以前のバージョンでは、デフォルトの証明で `aesop_cat` を記述していましたが、その戦術は今でも残っています。

`simp` 補題がほとんどの作業を実行します。それらの一部は公理そのものです: `Category.id_comp`、`Category.comp_id`、`Category.assoc`。最後のものは `(f ≫ g) ≫ h` を `f ≫ g ≫ h` に書き換えるため、`simp` はすべての括弧を右に移動します。関手公理 `Functor.map_id` と `Functor.map_comp` は `simp` 補題でもあり、`(F ⋙ G).map f = G.map (F.map f)` を示す `Functor.comp_map` も同様です。これらを使用して、`simp` は合成関手が合成を保存することを証明します。

```lean
example {C D E : Type*} [Category C] [Category D] [Category E] (F : C ⥤ D) (G : D ⥤ E)
    {X Y Z : C} (f : X ⟶ Y) (g : Y ⟶ Z) :
    (F ⋙ G).map (f ≫ g) = (F ⋙ G).map f ≫ (F ⋙ G).map g := by simp
```

戦術 `simp` は、すべての括弧を右に配置します。したがって、方程式 `f ≫ g = h ≫ k` は、より長い複合 `f ≫ g ≫ l` (`f ≫ (g ≫ l)` を意味します) 内では一致しなくなりました。属性 `@[reassoc]` はこれを修復します。結論 `f ≫ g = h ≫ k` を持つ補題 `square` に、2 番目の補題 `square_assoc` が追加されます。
```lean
square_assoc : ∀ {Z'} (l : Z ⟶ Z'), f ≫ g ≫ l = h ≫ k ≫ l
```
新しい補題は、`simp` が生成する括弧内で、同じ四角形の後にもう 1 つの矢印を付けて記述します。 Mathlib はこの方法で自然性正方形にタグを付けるため、`NatTrans.naturality_assoc` は `NatTrans.naturality` の隣に存在します。 @fig:ctml-reassoc は正方形とその `reassoc` 形式を描画し、有限集合のマップ上で両方をチェックします。

::: figure fig:ctml-reassoc {fig=f6-ctml-reassoc width=0.95}
方程式とその `reassoc` 形式。有限集合のマップ上でチェックされます。左: 正方形の `f ≫ g = h ≫ k`、$W = \{0, 1, 2, 3\}$、$X = \{0, 1\}$、$Y = \{0, \dots, 9\}$、$Z = \{0, 1, 2\}$。マップは $f(w) = w \bmod 2$、$g(x) = 2x$、$h(w) = 3w$、および $k(y) = 2 (y \bmod 2)$ で、両方のパスが $0, 1, 2, 3$ から $0, 2, 0, 2$ に送信します。右: 補題 `square_assoc` は、正方形の後に $l(0) = 0$ と $l(1) = l(2) = 1$ を含むマップ $l \colon Z \to \{0, 1\}$ を追加します。 $l$ が続く両方のパスは、$0, 1, 2, 3$ を $0, 1, 0, 1$ に送信します。
:::

補題 `square_assoc` は、`simp` がそのまま残して `h ≫ k ≫ l` に書き換えられるため、`f ≫ g ≫ l` に適用されます。これがなければ、証明はまず合成物を手作業で再度括弧で囲む必要があります。

::: check chk:ctml-automation
1. Lean の表記法で、最初に `G` を適用し、次に `F` を適用する複合関手は何ですか?
2. `@[reassoc]` は補題 `foo : f ≫ g = h` にどの補題を追加しますか?
3. `constNat` の自然性二乗がすべての `f` に当てはまるのはなぜですか?
:::
