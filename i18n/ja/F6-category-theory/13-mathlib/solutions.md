---
title: ソリューション
---

## 自分自身を確認してください

::: answer chk:ctml-categories
1. 最初のレベルは射の 1 つなので、`X ⟶ Y : Type 2` と `C : Type 3` です。
2. `g ≫ h ≫ k`。これは、結合性により $(k \circ h) \circ g$ である `g ≫ (h ≫ k)` が $k \circ (h \circ g)$ に等しいことを意味します。
3. `3 ≤ 5` であることが証明されます。
:::

::: answer chk:ctml-bundled
1. `GrpCat.{2} : Type 3` とその射は `Type 2` にあります。
2. `f.hom : R →+* S`、環準同型。
3. タイプ `R` 自体。 `(forget RingCat).obj (RingCat.of R) = R` は `rfl` によって成り立ちます。
:::

::: answer chk:ctml-automation
1. `G ⋙ F`、この本の$F \circ G$。
2. `foo_assoc : ∀ {Z'} (l : Z ⟶ Z'), f ≫ g ≫ l = h ≫ l`。
3. 両方の定数関手は `J` の各射を恒等式に送信するため、正方形は `𝟙 X ≫ f = f ≫ 𝟙 Y` となります。 `Category.id_comp` と `Category.comp_id` により、両側は `f` に等しくなります。
:::

::: answer chk:ctml-limits
1. `HasLimit F` と `IsPullback fst snd f g` は命題です。 `IsLimit t` は、最大 1 つの要素を持つデータのタイプです。
2. セクションは `F.obj j` の 1 つの要素 `x j` であり、唯一の条件は常に成立する `F.map (𝟙 j) (x j) = x j` です。したがって、頂点は `F.obj j` のコピーです。
3. `HasLimit F` の証明は限界円錐が存在することを示すだけです。名前を付けるには、Lean は `Nonempty (LimitCone F)` から要素を取得する必要があり、それには `Classical.choice` が必要です。
:::

::: answer chk:ctml-adjunctions
1. `(𝟭 (Type u)).obj α ⟶ (GrpCat.free ⋙ forget GrpCat).obj α`。展開後、これは `α` から `FreeGroup α` までの型の射であり、`a` をジェネレーター `FreeGroup.of a` に送信します。
2. `(yoneda.obj X').obj (op X)` は `unop (op X) ⟶ X'`、つまり `X ⟶ X'` です。
3. 仮説 `LocallySmall.{w} D`。この本のカテゴリは、定義上局所的に小さいです。 Mathlib では、`D` の射は `Type w` よりも大きな宇宙に存在する可能性があるため、仮説を述べる必要があります。
:::

::: answer chk:ctml-library
1. `Monad` フォルダー内に $12$ ファイルがあります。
2. 式 `F.map (f ≫ g) = F.map f ≫ F.map g` を出力します。ここで、`F : C ⥤ D` は関手であり、`f : X ⟶ Y` と `g : Y ⟶ Z` は `C` の射です。
3. `X Y : GrpCat` のタイプ `X ⟶ Y` として。その項は、1 つの準同型 `X →* Y` をラップする `GrpCat.Hom X Y` 型の構造です。
:::

::: answer chk:ctml-project
1. $j = 5$ では、$2 \lfloor 5/2 \rfloor = 4$ 以降、射 $4 \to 5$ になります。 $j = 6$では、$6$の正体。
2. はい。 $o(i) = 2i + 1$ にしましょう。次に、$j < 2i + 2$ のとき、つまり $j \le 2i + 1$ のとき、ちょうど $\lfloor j/2 \rfloor \le i$ になります。したがって、`half` には上部随伴 $o$ があり、これは上位随伴と下位随伴の両方です。
3. 各三角形恒等式は、同じソースとターゲットを持つプレオーダーの 2 つの射と同等であり、これらの射の型には、インスタンス `Preorder.subsingleton_hom` によって最大 1 つの要素があります。
:::

## 演習

::: solution exr:ctml-assoc-check
暗黙の引数は、オブジェクトのタイプ `obj` と、オブジェクト `W`、`X`、`Y`、および `Z` です。インスタンス引数は `self : Category.{u_1, u_2} obj` で、明示的な引数は `f`、`g`、および `h` です。 `obj : Type u_2` 以降、レベル `u_2` はオブジェクトに属し、`u_1` は射に属します。この本の表記では、方程式は $h \circ (g \circ f) = (h \circ g) \circ f$ となります。
:::

::: solution exr:ctml-preorder-instance
$\{0, 1, 2\}$ の各ペア $i \le j$ に対して射 `i ⟶ j` が 1 つあるため、$3$ が同一となり、さらに $3$、合計で $6$ になります。射は`homOfLE (by decide) : (0 : Fin 3) ⟶ 2`です。射 `f : (2 : Fin 3) ⟶ 0` は `leOfHom f : 2 ≤ 0` を与えますが、これは偽です。 $\{a, b\}$ のサブセット $A \subseteq B$ の場合、各要素はどちらのセットにも属さない、$B$ のみ、または両方に含まれるため、$3^2 = 9$ 射が存在します。
:::

::: solution exr:ctml-op-op
`op (op X)` という用語には `Cᵒᵖᵒᵖ` というタイプがあり、`X` には `C` というタイプがあります。 Lean の方程式は 1 つのタイプの 2 つの項を比較するため、このステートメントは証明の前に拒否されます。関手 `opOp C : C ⥤ Cᵒᵖᵒᵖ` は、`X` を `op (op X)` に、`f` を `f.op.op` に送信し、`opOpEquivalence C : Cᵒᵖᵒᵖ ≌ C` は 2 つのカテゴリが同等であると示します。 `αᵒᵖ` では、射 `op a ⟶ op b` は `α` の射 `b ⟶ a` であるため、まさに `b ≤ a`: 逆順序の圏のときに存在します。
:::

::: solution exr:ctml-forget-grp
オブジェクトは、$4$ 要素を持つ型である `G` のキャリアであり、射は剰余 $0, 1, 2, 3$ を $0, 1, 0, 1$ に送信する関数です。 2 つの射 `f f' : G ⟶ H` が同じ関数を持つ場合、準同型射の拡張性により `f.hom = f'.hom`、`GrpCat.ofHom` が `hom` を元に戻すので `f = f'` になります。したがって、関手は忠実です。準同型は、単位 $0$ を単位 $0$ に送信するため、値 `ZMod 2` の $1$ を持つ定数関数は準同型ではありません。
:::

::: solution exr:ctml-double-direct
```lean
def double2 : ℕ ⥤ ℕ where
  obj n := 2 * n
  map {m n} f := homOfLE (show 2 * m ≤ 2 * n by have := leOfHom f; omega)
```
`f : m ⟶ n` の場合、`leOfHom f` は `m ≤ n` を証明し、戦術 `omega` は `2 * m ≤ 2 * n` を証明し、`homOfLE` はそれを射に変換します。フィールド `map_id` と `map_comp` は、同じソースとターゲットを持つプレオーダー ℕ の射間の方程式です。これらは @prop:ctml-preorder-thin によって等しく、`cat_disch` がそれを証明します。
:::

::: solution exr:ctml-iso-epi
```lean
example {C : Type*} [Category C] {X Y : C} (f : X ⟶ Y) [IsIso f] : Epi f :=
  ⟨fun g h w => by simpa using congrArg (inv f ≫ ·) w⟩
```
`w : f ≫ g = f ≫ h`から、左側の`inv f`と合成すると`inv f ≫ f ≫ g = inv f ≫ f ≫ h`になります。 `simp` 補題 `IsIso.inv_hom_id_assoc` は `inv f ≫ f` をキャンセルし、`g = h` を残します。 Mathlib にもこれがインスタンスとして含まれているため、`inferInstance` もそれを証明しています。
:::

::: solution exr:ctml-const-nat
2 つの自然変換は、そのコンポーネントが等しい場合には等しくなります。 `constNat (𝟙 X) J` と `𝟙 _` のコンポーネントはすべて `𝟙 X` です。 `constNat (f ≫ g) J` と `constNat f J ≫ constNat g J` のコンポーネントはすべて `f ≫ g` です。したがって、`ext` は両方の方程式を証明します。これらは、`X` を `X` の定数関手に送信する関手 `C ⥤ (J ⥤ C)` の 2 つの公理であり、`f` を `constNat f J` に送信します。これは Mathlib の関手 `Functor.const J` であり、そのオブジェクトは `constNat` の定義ですでに使用されています。
:::

::: solution exr:ctml-map-comp
```lean
example {C D E : Type*} [Category C] [Category D] [Category E] (F : C ⥤ D) (G : D ⥤ E)
    {X Y Z : C} (f : X ⟶ Y) (g : Y ⟶ Z) :
    (F ⋙ G).map (f ≫ g) = (F ⋙ G).map f ≫ (F ⋙ G).map g := by
  simp only [Functor.comp_map, Functor.map_comp]
```
書籍内表記：$(G \circ F)(g \circ f) = G(F(g \circ f)) = G(F(g) \circ F(f)) = G(F(g)) \circ G(F(f)) = (G \circ F)(g) \circ (G \circ F)(f)$。
:::

::: solution exr:ctml-reassoc-read
`F.map f ≫ α.app Y = α.app X ≫ G.map f`の両辺を右側の`h`で合成し、括弧を`Category.assoc`だけ右に移動します。 `simp` 標準形式の項には `F.map f ≫ (α.app Y ≫ h)` が含まれますが、`F.map f ≫ α.app Y` は部分項ではありません。したがって、単純な正方形は一致せず、`_assoc` フォームは一致します。 $W$: パス​​ $f, g, l$ は、$0, 1, 0, 1$ および $0, 2, 0, 2$ を介して $0, 1, 0, 1$ に $0, 1, 2, 3$ を送信します。パス $h, k, l$ は、$0, 3, 6, 9$ および $0, 2, 0, 2$ を介して $0, 1, 0, 1$ に送信します。
:::

::: solution exr:ctml-floor
フロア $\lfloor x \rfloor$ は、最大 $x$ の最大の整数です。 $n \le \lfloor x \rfloor$の場合は$n \le \lfloor x \rfloor \le x$。 $n \le x$ の場合、$n$ は最大 $x$ の整数であるため、$n \le \lfloor x \rfloor$ になります。 Mathlib では、これは `Int.gc_coe_floor` で、付加物は `(Int.gc_coe_floor (α := ℚ)).adjunction` です。 $n$ の単位は $n \le \lfloor n \rfloor = n$、単位であるため、同型写像です。 $x$ のカウント単位は $\lfloor x \rfloor \le x$ であり、$x$ が整数の場合に正確に同型写像となります。床は包含の左随伴ではありません: $\lfloor 1/2 \rfloor \le 0$ および $1/2 \not\le 0$。天井です。
:::

::: solution exr:ctml-product-types
`pair X Y` の形状は、2 つのオブジェクト (`left` と `right`) 上の個別のカテゴリであり、アイデンティティのみを持ちます。セクションは、`left` に `X` の 1 つの要素と、`right` に `Y` の 1 つの要素を持つファミリーであり、互換性条件はアイデンティティに当てはまります。全単射は、セクション `x` をその 2 つのエントリのペアに送信し、ペアをファミリーに送り返します。その下にはコーンの脚が 2 つの突起であり、脚 `a` と `b` を備えたコーンのリフトにより、`w` が $(a(w), b(w))$ のペアに送信されます。
:::

::: solution exr:ctml-right-triangle
`forget GrpCat`の場合は$U$と書きます。 ID は $U(\varepsilon_G) \circ \eta_{UG} = 1_{UG}$ で、Leanでは次のようになります。
```lean
example (G : GrpCat.{u}) :
    GrpCat.adj.unit.app ((forget GrpCat).obj G) ≫ (forget GrpCat).map (GrpCat.adj.counit.app G)
      = 𝟙 _ :=
  GrpCat.adj.right_triangle_components G
```
要素上: $\eta_{UG}$ は、セット $G$ 上の空きグループ内の長さ $1$ の単語 $g$ に $g$ を送信し、$\varepsilon_G$ は $G$ 内の単語の文字を乗算します。したがって、その単語を $g$ に送り返します。複合体はキャリアのアイデンティティです。
:::

::: solution exr:ctml-terminal-iso
同型は`IsTerminal.uniqueUpToIso h h' : T ≅ T'`です。 `e e' : T ≅ T'` が 2 つの同型である場合、`e.hom = e'.hom` by `h'.hom_ext` は、両方とも `T'` への射であり、同じ `hom` を持つ 2 つの同型は等しいためです。 `Type 0` では、型 `Unit` と `Fin 1` にはそれぞれ 1 つの要素があるため、各型にはちょうど 1 つのマップがあり、同型により 1 つの要素が他の要素に送信されます。
:::

::: solution exr:ctml-yoneda
`F = yoneda.obj X'` の場合、定理により `(yoneda.obj X ⟶ yoneda.obj X') ≃ (X ⟶ X')` が得られます。マップは`η ↦ η.app (op X) (𝟙 X)`、`𝟙 X : unop (op X) ⟶ X`です。 `Fin 3` と `X = 1` および `X' = 2` の場合、右側の `1 ⟶ 2` には 1 つの要素があります。左側では、自然変換には各 `op W` に 1 つのコンポーネント、つまり `W ⟶ 1` から `W ⟶ 2` へのマップがあります。 `W ≤ 1` の場合、どちらのタイプにも 1 つの要素があり、`W = 2` の場合、最初の要素は空であるため、変換は 1 つだけです。両側に 1 つの要素があります。
:::

::: solution exr:ctml-design
インスタンス `[Group G]` はセミバンドルです。キャリア `G` はパラメータであり、操作はインスタンス内に存在します。オブジェクト `G : GrpCat` がバンドルされています。1 つの項がキャリアとインスタンスを保持します。 `G →* H` 型はバンドルされた射です。1 つの構造が関数と、その演算を尊重する証明を保持します。バンドルされたマップの複合体は、その証明を使用して構築された新しい構造 `g.comp f` であるため、クラス検索で $g \circ f$ が準同型であることを証明する必要はありません。線形写像 `M →ₗ[R] N` は加算の下でアーベル群を形成するため、`ModuleCat R` の hom 型は第 9 章の前加法範疇に必要な構造を保持します。カテゴリのオブジェクトは 1 つのタイプの用語であり、半バンドル グループはタイプとインスタンスの 2 つのものであるため、グループのカテゴリにはバンドル形式が必要です。
:::

::: solution exr:ctml-gaft
この本の証明では、カンマ カテゴリ $(X \downarrow G)$ は Mathlib では `StructuredArrow X G` であり、その完全性は `G` が保持する `D` の制限から来ています。ステップ 2 (ソリューション セットと積からの弱い初期オブジェクト) は、`has_weakly_initial_of_weakly_initial_set_and_hasProducts` です。ステップ 3 と 4 は、すべての準同型の結合イコライザーからの初期オブジェクトであり、`hasInitial_of_weakly_initial_and_hasWideEqualizers` です。各カンマ カテゴリの最初のオブジェクトはユニバーサル矢印であり、`isRightAdjointOfStructuredArrowInitials` はこれらを左随伴に変換します。ワイド イコライザーは、弱初期オブジェクトの準同型によってインデックス付けされ、`HasLimitsOfSize.{w, w} D` は、形状が `Type w` に存在するダイアグラムの制限のみを提供します。したがって、証明にはこれらの準同型が `Type w` の型に対応する必要があり、`LocallySmall.{w} D` がそれを提供します。この本では、ステップ 1 で同じ仮説を使用します。ここでは、そのカテゴリは定義上局所的に小さいため、そのカンマ カテゴリは完全で局所的に小さいです。
:::

::: solution exr:ctml-compute
本のピンで、スクリプトは `Limits` および $12$ サブフォルダーの先頭に $42$ ファイルを印刷します。最大のものは、$75$ ファイルを含む `Shapes`、$32$ を含む `Preserves`、および $18$ を含む `Types` で、すべての数を合計すると、$214$ になります。フォルダー `Mathlib/Algebra/Category` には $154$ ファイルがあり、その最大のサブフォルダーは、$76$ を含む `ModuleCat`、$27$ を含む `Grp`、および $17$ を含む `Ring` です。
:::

::: solution exr:ctml-lean
単調性の証明には $m \le n$ から $2m \le 2n$ がかかります。 `show` は関数 `fun n => 2 * n` を引数に適用して目標を示し、`omega` は不等式を証明します。

```lean
def double : ℕ ⥤ ℕ :=
  Monotone.functor (f := fun n : ℕ => 2 * n) (fun a b h => show 2 * a ≤ 2 * b by omega)

example : double.obj 3 = 6 := rfl
```
:::
