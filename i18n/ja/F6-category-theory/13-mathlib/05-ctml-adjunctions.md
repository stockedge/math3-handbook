---
title: 随伴、米田と随伴関手定理
---

このセクションでは、フリー グループを主な例として、Mathlib の第 6 章の付属部分を読みます。次に、第 4 章の米田補題と第 7 章の一般随伴関手定理を Mathlib の記述どおりに記述します。

## 付属品

[[adjunction|adjunction]] $F \dashv G$ (@def:adj-adjunction) は、Mathlib の構造体であり、その単位とカウント (@thm:adj-unit-counit) によって与えられます。

```lean
structure Adjunction (F : C ⥤ D) (G : D ⥤ C) where
  unit : 𝟭 C ⟶ F.comp G
  counit : G.comp F ⟶ 𝟭 D
  left_triangle_components (X : C) :
    dsimp% F.map (unit.app X) ≫ counit.app (F.obj X) = 𝟙 (F.obj X) := by cat_disch
  right_triangle_components (Y : D) :
    dsimp% unit.app (G.obj Y) ≫ G.map (counit.app Y) = 𝟙 (G.obj Y) := by cat_disch
```

タイプ `F ⊣ G` は `Adjunction F G`、`F.comp G` は `F ⋙ G` です。 counit の後の 2 つのフィールドは、一度に 1 つのコンポーネントの三角形の単位です。本の表記では$\varepsilon_{FX} \circ F(\eta_X) = 1_{FX}$と$G(\varepsilon_Y) \circ \eta_{GY} = 1_{GY}$と読みます。マーク `dsimp%` は、`(F ⋙ G).obj X` が `G.obj (F.obj X)` として表示されるように、最初に定義によってステートメントを単純化するように Lean に要求します。

@def:adj-adjunction の定義では、代わりにホム集合の自然な全単射が使用されます。関数 `Adjunction.mkOfHomEquiv` は、このような全単射を付属語に変換します。その入力は、フィールド `homEquiv X Y : (F.obj X ⟶ Y) ≃ (X ⟶ G.obj Y)` と 2 つの自然方程式を含む構造体です。全射から `𝟙 (F.obj X)` のイメージとしてユニットとカウントを構築します。 `adj : F ⊣ G` という用語は、全単射を `adj.homEquiv X Y` として返します。

## フリーグループ

タイプ `α` の自由グループは `FreeGroup α` であり、そのユニバーサル プロパティは各グループ `G` の全単射 `FreeGroup.lift : (α → G) ≃ (FreeGroup α →* G)` です。関手 `GrpCat.free : Type u ⥤ GrpCat` は `α` を `GrpCat.of (FreeGroup α)` に送信します。

::: theorem thm:ctml-free-group-adjunction (Mathlib の自由群付加関数)
関手 `GrpCat.free` は、忘却関手 `forget GrpCat` に隣接したままになります。 Mathlib では付加法は `GrpCat.adj : GrpCat.free ⊣ forget GrpCat.{u}` です。
:::

::: proof
Mathlib は `Adjunction.mkOfHomEquiv` を全単射に適用します
```lean
(GrpCat.free.obj α ⟶ G) ≃ (α ⟶ (forget GrpCat).obj G)
```
3 つのステップで構築されます。 `GrpCat` の射は `ConcreteCategory.homEquiv` により準同型射 `FreeGroup α →* G` となり、準同型射は `FreeGroup.lift.symm` により関数 `α → G` となり、関数は `TypeCat.homEquiv.symm` により型の射となります。 `α` の自然性は、生成元に同意する自由群からの 2 つの準同型が等しいため成立します (`FreeGroup.ext_hom`)。これが@prop:adj-free-groupの証です。
:::

::: lean thm:ctml-free-group-adjunction
:::

Mathlib のさらに 2 つの自由関数は同じ形式です。 `AddCommGrpCat.adj` は自由アーベル群の加法であり、`CommRingCat.adj` は変数 `α` の $\mathbb{Z}$ 上の多項式の可換環 `MvPolynomial α ℤ` の加法です。これらは@ex:adj-free-threeの無料オブジェクトです。付属の三角形のアイデンティティはフィールドなので、それぞれに使用できます。

```lean
example {C D : Type*} [Category C] [Category D] {F : C ⥤ D} {G : D ⥤ C} (adj : F ⊣ G) (Y : D) :
    adj.unit.app (G.obj Y) ≫ G.map (adj.counit.app Y) = 𝟙 (G.obj Y) :=
  adj.right_triangle_components Y
```

## 米田補題

米田埋め込み (@def:yon-embedding) は、`Type v₁` の射を持つカテゴリ `C` の `yoneda : C ⥤ Cᵒᵖ ⥤ Type v₁` です。 `X` を値 `unop Y ⟶ X` でプレシーフ `yoneda.obj X` に送信します。 `C` の射は `Type v₁` に存在するため、プレシーフは `Type v₁` の値をとり、`C` が局所的に小さいという条件が宇宙レベルで成立します。

::: theorem thm:ctml-yoneda (Mathlib の米田補題)
`C` のオブジェクト `X` とプレシーフ `F : Cᵒᵖ ⥤ Type v₁` の場合、Mathlib には全単射があります。
```lean
yonedaEquiv : (yoneda.obj X ⟶ F) ≃ F.obj (op X)
```
これは、自然な変換 `η` を `η.app (op X) (𝟙 X)` に送信します。その逆は、`ξ` をコンポーネント `f ↦ F.map f.op ξ` を持つ変換に送信します。
:::

::: proof
これは、@thm:yon-lemma のパート 1 であり、$\alpha \mapsto \alpha_X(1_X)$ とその逆の $\alpha^x_Y(f) = F(f)(x)$ です。 Mathlib では、2 つのマップが互いに逆であることの証明は、`ext` の後に `simp` が続き、`η` の自然性が `NatTrans.naturality_apply` の形式になります。
:::

::: lean thm:ctml-yoneda
:::

本の $\operatorname{Hom}(-, X)$ は `yoneda.obj X`、本の $F(X)$ は `F.obj (op X)`、本の射 $f \colon Y \to X$ は `Cᵒᵖ` に `f.op` として現れます。補題の 3 つの例: `F = yoneda.obj X'` の場合、表現可能なプレシーブと射の自然変換の間の全単射、@thm:yon-embedding の米田埋め込みである `X ⟶ X'` が得られます。予約注文のプレシーフの場合、各 `W ≤ U` に `W ≤ V` がある場合、正確に `U ≤ V` と表示されます。モノイドの 1 オブジェクト カテゴリの場合、$M$ から右 $M$ セット $S$ への右 $M$ セットのマップは、$S$ の要素に対応すると述べています。

## 一般的な随伴関数定理

一般随伴関手定理 (@thm:aft-general) はファイル `Adjunction/AdjointFunctorTheorems.lean` にあります。ソリューション セット条件 (@def:aft-solution-set) は、ソリューション セットのインデックス タイプ `ι` が固定ユニバース `Type w` に存在する定義 `SolutionSetCondition G` です。定理は次のようになります。

```lean
lemma isRightAdjoint_of_preservesLimits_of_solutionSetCondition [HasLimitsOfSize.{w, w} D]
    [PreservesLimitsOfSize.{w, w} G] (hG : SolutionSetCondition.{w} G)
    [LocallySmall.{w} D] : G.IsRightAdjoint
```

この本の「完全」は `HasLimitsOfSize.{w, w} D` で、形状が小さい図の限界は `Type w` です。この本のセットは `Type w` の型であり、`LocallySmall.{w} D` は、`D` の各 hom 型が `Type w` の型と同等であることを要求します。結論 `G.IsRightAdjoint` は命題です。これは、左共結合が存在し、`G.leftAdjoint` が選択によって 1 つを選択することを示しています。 @thm:aft-general の逆方向は、`solutionSetCondition_of_isRightAdjoint` と同じファイル内にあり、右隣接要素が制限を保持するという事実 (@thm:adj-preserves-limits) は、ファイル `Adjunction/Limits.lean` 内の `Adjunction.rightAdjoint_preservesLimits` です。 Mathlib での証明は本の証明に従います。解セットと積からの弱い初期オブジェクト、次にそれからの初期オブジェクトとワイド イコライザーが各カンマ カテゴリに含まれます。

::: check chk:ctml-adjunctions
1. タイプ `α` の場合、`GrpCat.adj.unit.app α` のタイプは何ですか?
2. `F = yoneda.obj X'`の場合、@thm:ctml-yonedaのタイプ`F.obj (op X)`は何ですか?
3. Mathlib の一般随伴関手定理のうち、本書の記述に対応するものがない仮説はどれですか?またその理由は何ですか?
:::
