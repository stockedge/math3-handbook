---
title: 「リーンの強さ」
---

Lean のセット モデルには、ユニバースごとにセットが必要です。このセクションでは、これらの集合にアクセスできない基数が必要な理由を示し、Leanと集合論を比較します。

## 宇宙にはアクセスできないものが必要です

集合モデルのユニバースは、Leanのルールに基づいて閉じられた集合 $U$ でなければなりません。それぞれの $a \in A$ が $A \in U$ と $B(a) \in U$ の場合は、$\prod_{a \in A} B(a) \in U$ になります。また、$U$ は $\mathbb{N}$ とそのメンバーに対する W タイプを保持します。カルネイロは、そのような集合はグロタンディーク宇宙であり、$\lambda$ がアクセスできない基数 [@carneiro2019] である場合、累積階層のステージ $V_\lambda$ はこれらの特性を持つと指摘しています。 @fig:tstr-universes はステージを示します。

::: figure fig:tstr-universes {fig=f7-tstr-universes width=1.0}
累積階層の段階としてのLeanの世界。 `Prop` は 2 つの真理値のセットです。アクセスできない基数 $\kappa_0 < \kappa_1$ では、`Type 0` は $V_{\kappa_0}$、`Type 1` は $V_{\kappa_1}$ です。 $V_{\kappa_0}$ のメンバーが $\kappa_0$ 未満の製品は $V_{\kappa_0}$ に残るため、`Type 0` は Π で閉じられます。有限集合のステージ $V_\omega$ は、$\mathbb{N}$ を保持しないため十分ではありません。
:::

アクセスできないものは避けられません。以下で @prop:tstr-lean-zfc が述べているように、Leanは $\mathrm{Con}_{\mathsf{ZFC}}$ を証明します。 ZFC が Lean がサウンドセットモデルを持っていることを証明した場合、Lean が証明する算術の各文が真実であることが証明されます。したがって、ZFC が一貫している場合、$\mathrm{Con}_{\mathsf{ZFC}}$ が証明されますが、これは @thm:inc-second と矛盾します。したがって、Leanのセットモデルには ZFC を超える公理が必要です。

## ヴェルナーの定理

アクセスできない基数が $n$ あるという公理を使用して、ZFC に対して $\mathsf{ZFC}_n$ を記述します。 Werner はユニバースに $\mathrm{Type}_1$ から $\mathrm{Prop} : \mathrm{Type}_1$ まで番号を付けるため、彼の $\mathrm{Type}_1$ はLeanの `Type 0` になります。 $n$ 宇宙 $\mathrm{Type}_1, \ldots, \mathrm{Type}_n$ を使用した帰納的構成の微積分については、$\mathrm{CIC}_n$ と書きます。 Werner は、記述 (TTDA) と選択 (TTCA) [@werner1997] の中間公理と 2 つの型理論公理を除外して、2 つの階層を両方向で比較しました。

::: theorem thm:tstr-werner (Sets in types, types in sets, after Werner) {lean="none: the statement needs models of CIC in ZFC with inaccessible cardinals, which are not defined in Lean"}
1. $\mathsf{ZFC}_{n-1}$ が一貫している場合、$n \ge 1$ の中間の TTDA と TTCA が除外された $\mathrm{CIC}_n$ も一貫しています。
2. ZFC は、中間、TTDA、TTCA を除いた $\mathrm{CIC}_3$ でエンコードできます。
:::

定理は証明なしで述べられています。パート 1 は、@sec:tstr-set-model のようなセット モデルで、アクセスできない基数でユニバースがステージ $V_{\kappa}$ として読み取られます (Werner の定理 16)。パート 2 では、Aczel の方法 (@sec:tstr-weak) によってセットを十分に根拠のあるツリーとしてエンコードし、Werner はそれを Coq (定理 19) でチェックしました。 Werner 氏は、エンコードでは 2 つのユニバースのみが使用されるため、ZFC にはこれらの公理を備えた $\mathrm{CIC}_2$ で十分であると述べています。アクセスできない $n$ について、Werner はエンコーディングを下位ユニバースにコピーし、除外された中間と TTDA を使用して $\mathsf{ZFC}_n$ を $\mathrm{CIC}_{n+2}$ にエンコードできると述べています (定理 20)。この結果は予想されたもので、コピーがアクセス不能であることの証明は Coq では完了していませんでした。 @fig:tstr-werner は 2 つの方向を示します。

::: figure fig:tstr-werner {fig=f7-tstr-werner width=1.0}
@thm:tstr-wernerの2方向。左は集合理論 $\mathsf{ZFC}_0, \mathsf{ZFC}_1, \mathsf{ZFC}_2$、右は型理論 $\mathrm{CIC}_1$ ～ $\mathrm{CIC}_4$。 $\mathsf{ZFC}_n$から$\mathrm{CIC}_{n+1}$までの矢印がセットモデルです。 $\mathrm{CIC}_{n+2}$ から $\mathsf{ZFC}_n$ への矢印はエンコーディングであり、Werner 氏は $n \ge 1$ を予想しています。これらの予想される矢印が当てはまる場合、2 つのはしごは交互に配置されるため、それらの結合は等一貫性になります。
:::

## カルネイロのLeanモデル

Carneiro は Lean 3 の型理論を作成し、そのセット モデル [@carneiro2019] を構築しました。

::: theorem thm:tstr-carneiro (The set model of Lean, after Carneiro) {lean="none: the set model of Lean with strong limit cardinals is not defined in Lean"}
$\kappa_0 < \kappa_1 < \cdots$ を強力な制限基数とし、十分にアクセスできないものとします。 `Prop` を $\{\emptyset, \{\emptyset\}\}$ として、`Type u` を $V_{\kappa_u}$ として読み取ると、3 つの公理を備えたLean 3 の型理論の各導出の健全なモデルが得られます。したがって、各 $n$ に対して、アクセスできない基数が $n$ 存在するという公理を備えた ZFC が矛盾しない場合、Leanは矛盾しません (系 6.8)。
:::

定理は証明なしで述べられており、@thm:lkern-carneiro のパート 1 です。 $\bot$ の証明には有限数のユニバースが使用されるため、有限数のアクセス不可能なもので十分です。カルネイロ氏はアクセスできない人の正確な数を明らかにしていない。

::: proposition prop:tstr-lean-zfc (Lean is stronger than ZFC) {lean="none: this library has only the facts on an inaccessible cardinal, not the statement that ZFC is consistent"}
Lean は ZFC の一貫性を証明します。より正確には、$n + 2$ ユニバースのLeanは $\mathrm{Con}_{\mathsf{ZFC}_n}$ を証明します。
:::

その命題は証拠なしに述べられている。 Carneiro 氏は、Werner 氏の集合論のエンコーディングが [@carneiro2019] にわずかな変更を加えて Lean で再現されているため、そう主張しています。 @thm:tstr-carneiro を使用すると、Leanを @fig:tstr-opening のはしごに配置します。

## マスリブ

Mathlib は、Lean 内で集合のモデルを構築します。型 `PSet.{u}` は、コンストラクター `PSet.mk` を持つ構造体であり、型 `α : Type u` と関数 `α → PSet.{u}` を取ります。これは W タイプの木であり、`ZFSet.{u}` はその外延等価による商です。定理 `Cardinal.IsInaccessible.univ` は、基数 `Cardinal.univ.{u, v}` がアクセスできないことを示しています。この基数は、より高い宇宙から見た `Type u` の基数の番号です。セットモデルではアクセス不可の$\kappa_u$となります。 @exr:tstr-lean-zfset は、2 つの名前をユニバース レベルで読み取ります。

::: check chk:tstr-strength
1. `ZFSet.{0}` が `Type 0` ではなく、`Type 1` に存在するのはなぜですか?
2. @thm:tstr-wernerでは、$\mathrm{CIC}_3$のセットモデルはどのアクセス不可を使用しますか?
:::
