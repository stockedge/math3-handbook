---
title: Mathlib の制限
---

このセクションでは、Mathlib の第 5 章の制限について説明します。 Mathlib は、データとして与えられる極限を、命題として極限が存在するという事実から分離します。このセクションには、タイプの制限とプルバック スクエアの両方が表示されます。

## コーンとリミットコーン

このセクションの名前は、名前空間 `CategoryTheory.Limits` にあります。 `C` の形状 `J` の図は関手 `F : J ⥤ C` であり、[[cone-over-diagram|cone]] (@def:lim-cone) は頂点と自然変換を備えた構造です。

```lean
structure Cone (F : J ⥤ C) where
  pt : C
  π : (Functor.const J).obj pt ⟶ F
```

頂点は `t.pt` で、`F.obj j` への脚は `t.π.app j` です。限界円錐 (@def:lim-limit) は普遍的な性質を持つ円錐であり、Mathlib は普遍的な性質をデータとして保存します。

```lean
structure IsLimit (t : Cone F) where
  lift : ∀ s : Cone F, s.pt ⟶ t.pt
  fac : ∀ (s : Cone F) (j : J), lift s ≫ t.π.app j = s.π.app j := by cat_disch
  uniq : ∀ (s : Cone F) (m : s.pt ⟶ t.pt) (_ : ∀ j : J, m ≫ t.π.app j = s.π.app j), m = lift s := by
    cat_disch
```

項 `h : IsLimit t` は、各錐体 `s` の射 `h.lift s`、足で往復するという証明 `fac`、およびそれが唯一のものであるという証明 `uniq` を保持します。 `uniq` は `lift` を修正するため、`IsLimit t` の 2 つの項は等しく、Mathlib にはインスタンス `Subsingleton (IsLimit t)` があります。同じことが終端オブジェクトにも当てはまります。`IsTerminal T` は空のダイアグラムの極限であり、`IsTerminal.uniqueUpToIso` は @prop:lim-terminal-unique の 2 つの終端オブジェクト間の同型を与えます。

## 命題 `HasLimit`

限界の存在は命題です。

::: definition def:ctml-has-limit (制限あり)
関手 `F : J ⥤ C` の場合、命題 `HasLimit F` は `F` の極限円錐があることを示しています。そのフィールドは `exists_limit : Nonempty (LimitCone F)` で、`LimitCone F` は `IsLimit` の項を持つ円錐です。
:::

::: lean def:ctml-has-limit
:::

命題の証明にはデータが含まれないため、`HasLimit F` の証明ではどの制限が指定されるかがわかりません。次に、Mathlib は選択公理に従って 1 つを選択します: `getLimitCone F` は `Classical.choice HasLimit.exists_limit` です。選択した円錐の頂点は `limit F` で、その脚は `limit.π F j` です。円錐 `c` からの射は `limit.lift F c : c.pt ⟶ limit F` です。補題 `limit.hom_ext` は、各 `j` の `f ≫ limit.π F j = f' ≫ limit.π F j` のときに 2 つの射 `f f' : X ⟶ limit F` が等しいことを示します。これは、証明が使用する形式の、@def:lim-limit の普遍的なプロパティの一意性の部分です。 @fig:ctml-limits は 2 つのフォームを並べて設定します。

::: figure fig:ctml-limits {fig=f6-ctml-limits width=0.95}
タイプのカテゴリにおける $X = \{0, 1\}$ と $Y = \{0, 1, 2\}$ の積に対する、命題 `HasLimit` に対するデータ `IsLimit`。左: 頂点 $X \times Y$ を持つ円錐 $t$ の `IsLimit t` の項。これは、頂点 $\{0, 1, 2, 3\}$ と脚 $n \mapsto n \bmod 2$ および $n \mapsto n \bmod 3$ を持つ円錐について示されている、各円錐 $s$ の揚力を保持します。リフトは $0, 1, 2, 3$ を $(0, 0), (1, 1), (0, 2), (1, 0)$ に送ります。これは、足で移動する唯一のマップです。右: `HasLimit F` の証明にはデータが含まれておらず、`limit F` は `Classical.choice` によって選択された円錐の頂点です。
:::

2 つの形式は 2 つの目的を果たします。以下の型の制限など、その制限を指定する構造では、`IsLimit` が与えられ、計算されます。ある程度の制限のみを必要とする定理は、`HasLimit` を仮定し、`limit F`、`limit.lift`、および `limit.hom_ext` で機能します。カテゴリには、クラス `HasLimitsOfSize.{v₁, u₁} C` によるサイズのすべての制限があります。 `J : Type u₁` と `Type v₁` の射を含むすべての `F : J ⥤ C` に対して `HasLimit F` を要求します。クラス `HasLimits C` は、`J` とその射が `C` の射の世界に存在する場合です。

## 型の制限

@prop:lim-set により、セットのダイアグラムの制限は、互換性のあるファミリのセットになります。 Mathlib は型に対してこの制限を構築します。

::: proposition prop:ctml-types-limits (型の制限)
`J : Type v` を圏、`F : J ⥤ Type (max v u)` を関手とします。円錐 `Types.limitCone F` の頂点は、`x j : F.obj j` を持つファミリー `x` のタイプ `F.sections` です。このようなファミリは、各 `f : j ⟶ j'` に対して `F.map f (x j) = x j'` を満たします。その脚はマップ`x ↦ x j`です。 `Types.limitConeIsLimit F`のリミットコーンです。
:::

::: proof
円錐 `s` とその頂点の要素 `v` の場合、リフトは `v` をファミリー `j ↦ s.π.app j v` に送信します。 `s.π` の自然性により家族は互換性があり、リフトはその定義により脚で通勤します。脚で通勤する射 `m` は、各 `j` に対して `(m v) j = s.π.app j v` を持つため、`m` がリフトになります。これが@prop:lim-setの証明であり、`Types.limitConeIsLimit`の定義もそれに続きます。
:::

::: lean prop:ctml-types-limits
:::

ユニバース `max v u` は、シェイプ `J` を図のタイプよりも下位のユニバースに存在させます。同じファイル内のインスタンスでは、カテゴリ `Type u` にすべての制限があり、行 `example : HasLimits (Type u) := inferInstance` がそれをチェックします。ここではタイプの 3 つの制限を示します。

1. *製品。* `X Y : Type u` の場合、関手 `pair X Y` は、その形状として 2 つのオブジェクト上の離散カテゴリを持ちます。セクションは `X` の要素と `Y` の要素であるため、`(Types.limitCone (pair X Y)).pt` は `X` と `Y` の積になります。
2. *端子タイプ。* 空の図には空のファミリーという 1 つのセクションがあるため、その制限は 1 つの要素を持つタイプ (`Type u` の端子オブジェクト) です。
3. *プルバック。* マップ `f : X ⟶ Z` および `g : Y ⟶ Z` の場合、cospan のセクションは、$(x, y, z)$ と $f(x) = z = g(y)$、つまり @ex:lim-pullbacks のプルバックです。

## プルバックスクエア

プルバックについては、Mathlib にはすでに描かれた正方形に関する命題もあります。

```lean
structure IsPullback {P X Y Z : C} (fst : P ⟶ X) (snd : P ⟶ Y) (f : X ⟶ Z) (g : Y ⟶ Z) : Prop
    extends CommSq fst snd f g where
  isLimit' : Nonempty (IsLimit (PullbackCone.mk _ _ w))
```

ステートメント `IsPullback fst snd f g` は、正方形が `CommSq` によって往復し、その円錐が極限であることを示しています。フィールド `isLimit'` はデータ `IsLimit` を `Nonempty` でラップするため、`IsPullback` は命題になります。このようなステートメントは、データが持つ選択肢を持たずに、補題の貼り付け (@prop:lim-pasting) のように、渡したり組み合わせたりすることができます。

::: check chk:ctml-limits
1. `IsLimit t`、`HasLimit F`、`IsPullback fst snd f g` のどれが命題ですか?
2. タイプのカテゴリで、`J` が 1 つのオブジェクトとその ID のみを持つ場合、`Types.limitCone F` の頂点は何ですか?
3. なぜ `limit F` に選択公理が必要なのでしょうか?
:::
