---
title: 「リンク: 宇宙の大きさ」
---

このセクションは、セットの累積階層を構築し、セットの側からLeanの世界と出会う F3 と出会います。それぞれの宇宙をセットとして読み取り、その大きさを尋ねます。後の章はそれに依存しません。

## ユニバースのサイズ {#sec:univ-link-f3 link=F3}

F3 は、@def:stl-universe-level: `Type u : Type (u + 1)` の [[universe-level|universe level]] としてLeanのユニバースに遭遇し、`Type u` を超えて定量化するタイプは 1 つ上のレベルに存在します。この章では、レベル 0 の `Prop`、`imax` によるレベル式、および `Prop` が述語であるルールを追加しました。 F3 は、[[inaccessible-cardinal|inaccessible Cardinal]] (@def:cum-inaccessible)、つまり数えられない通常の強い制限 $\kappa$ も定義しました。 $\kappa$ にアクセスできない場合、累積階層のステージ $V_\kappa$ は ZFC (@thm:cum-inaccessible-model) のモデルになります。

Lean の集合モデルは、型を集合として、項をメンバーとして、Π 型を依存関数の集合として読み取ります。命題は最大 1 つのメンバーを含むセットとして読み取られるため、`Prop` は 2 つの真理値のセット $\{\emptyset, \{\emptyset\}\}$ として読み取られます。命題のすべての証明は同じ値を持ち、定義上の証明の無関係性が検証されます (@prop:univ-irrelevance)。 `Prop` への Π 型は命題であるため、モデルはそれを真理値としても読み取ります。@sec:tstr-set-model で説明されているように、各因子が空でない場合は $\{\emptyset\}$ として、それ以外の場合は $\emptyset$ として読み取ります。

`Type u` は $V_{\kappa_u}$ として読み取られます。$\kappa_0 < \kappa_1 < \kappa_2 < \dots$ はアクセスできない基数です。宇宙はそのメンバー全体にわたってΠ型の下で閉じられなければなりません。 $\kappa$ が通常の強力な制限である場合、$\kappa$ セットよりも少ない製品 (各セットのメンバー数が $\kappa$ よりも少ない) では、メンバーの数が $\kappa$ より少なくなり、ここでアクセス不能が発生します。ユニバース `Type u` は `Type (u + 1)` のメンバーであるため、$V_{\kappa_u} \in V_{\kappa_{u+1}}$、および枢機卿が増加する必要があります。 Carneiro は、各ユニバース [@carneiro2019] に 1 つずつ、アクセスできない基数を使用して、ZFC のLeanの型理論のモデルを構築します。 @fig:univ-sizesに画像が表示されます。

::: figure fig:univ-sizes {fig=f7-univ-sizes width=1.0}
セットモデルのLeanの世界。 `Prop` は 2 つの真理値のセットです。 `Type`、`Type 1`、および `Type 2` は、アクセスできない基数にある累積階層の $V_{\kappa_0} \in V_{\kappa_1} \in V_{\kappa_2}$ ステージです。各宇宙は次の宇宙のメンバーであり、それぞれはそのメンバー上の Π タイプの下で閉じられています。
:::

Mathlib は、Leanの内部の小ささを述べています。 `α : Type v` の場合、命題 `Small.{u} α` は、`α` があるタイプの `Type u` と同等であることを示しています。セット モデルでは、`Small.{u} α` は、`α` のセットのメンバーが $\kappa_u$ よりも少ないことを示します。定理 `not_small_type : ¬Small.{u} (Type (max u v))` は、`Type u` には `Type u` にコピーが存在しないことを示しており、これは $|V_{\kappa_u}| = \kappa_u$ と一致します。すべての集合のクラスが集合ではないという ZFC の規則の型形式であり、@thm:univ-hurkens のLean形式は同種の証明を与えます。

このモデルは、これらのアクセスできない基数を含む ZFC が一致する場合、Leanが一致することを示しています。 ZFCを超えるある程度の強度が必要です。 Lean のユニバースは ZFC のモデル (Mathlib では `ZFSet`) を保持します。したがって、Leanが一貫していることを ZFC で証明すると、ゲーデルの第 2 定理 (@thm:inc-second) に反して、ZFC が一貫していることが証明されます。第 13 章では、Leanの強みを集合論の強みと比較します。

::: check chk:univ-sizes
1. セット モデルでは、`∀ α : Type, Nonempty α → Nonempty α` のセットには何人のメンバーがいますか?
2. `Type 0` を遺伝的に有限な集合の集合である $V_\omega$ として読み取れないのはなぜですか?
:::
