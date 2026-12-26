---
title: m度
---

リダクションでは 2 つのセットを比較します。互いに還元する集合は同等に難しいので、それらを 1 つのクラスにグループ化します。

::: definition def:tdeg-m-degree (m度)
$A, B \subseteq \mathbb{N}$ のセットは、$A \le_m B$ および $B \le_m A$ の場合、*m に相当*、$A \equiv_m B$ と書かれます。 $A$ の **m 度** は、クラス $\deg_m(A) = \{ B : B \equiv_m A \}$ です。 $A \le_m B$の場合は$\deg_m(A) \le \deg_m(B)$と書きます。同様に、$\le_1$ は $A \equiv_1 B$ と $1$ 度を与えます。
:::

::: lean def:tdeg-m-degree
:::

@prop:rice-transitive により、$\equiv_m$ は帰納的かつ推移的であり、その形式は対称的です。つまり同値関係ということになります。順序は明確に定義されています。$A \equiv_m A'$、$B \equiv_m B'$、$A \le_m B$ の場合は、$A' \le_m A \le_m B \le_m B'$ です。たとえば、$K \equiv_1 K_0$ by @prop:rice-k-k0、つまり $\deg_m(K) = \deg_m(K_0)$ です。

$A$ と $B$ の *結合* は $A \oplus B = \{ 2x : x \in A \} \cup \{ 2x + 1 : x \in B \}$ です。偶数には $A$ のコピーが保持され、奇数には $B$ のコピーが保持されます。

::: proposition prop:tdeg-m-order (m度のオーダー)
1. 関係 $\le$ は m 次の半順序です。
2. $\deg_m(A \oplus B)$ は、$\deg_m(A)$ と $\deg_m(B)$ の最小上限です。
3. $\deg_m(\emptyset) = \{ \emptyset \}$と$\deg_m(\mathbb{N}) = \{ \mathbb{N} \}$。 $A$ が決定可能で、$B \ne \emptyset, \mathbb{N}$ の場合は、$A \le_m B$。
4. c.e と m に等しい集合。セットはC.E.摂氏 m 度の範囲内でセットの場合、$\deg_m(K)$ が最大です。
:::

::: proof
1. 再帰性と推移性は @prop:rice-transitive から来ています。 $\deg_m(A) \le \deg_m(B) \le \deg_m(A)$ の場合は $A \equiv_m B$ となるため、2 つの度は等しくなります。
2. マップ $x \mapsto 2x$ および $x \mapsto 2x + 1$ は、$A$ および $B$ を $A \oplus B$ に削減します。 $f$ は $A$ を $C$ に削減し、$g$ は $B$ を $C$ に削減します。 $h(2x) = f(x)$と$h(2x + 1) = g(x)$を設定します。次に、$h$ は合計で計算可能であり、$h$ は $A \oplus B$ を $C$ に縮約します。
3. $f$ によって $B$ が $\emptyset$ に減らされ、次に $x \in B \iff f(x) \in \emptyset$ になるため、$B = \emptyset$ になります。 $\mathbb{N}$の場合も同様です。ここで、$b \in B$ と $c \notin B$ とします。 $A$ は決定可能であるため、$x \in A$ のマップ $f(x) = b$ および $x \notin A$ の $f(x) = c$ は計算可能であり、$A$ を $B$ に短縮します。
4. 最初のクレームは @prop:cenum-union です。毎西セットは@exr:rice-k-completeによる$\le_1 K$、$K$はc.eです。 (@prop:cenum-k-ce)。
:::

::: lean prop:tdeg-m-order
:::

したがって、決定可能なセットの m 次数は $\{ \emptyset \}$、$\{ \mathbb{N} \}$ であり、他のすべてについては 1 次数であり、最初の 2 つを除くすべての次数より下にあります。 @fig:tdeg-m-degrees はある程度のボリュームを描きます。 $K$ と $\overline{K}$ は比類のないものです。 $K \le_m \overline{K}$ の場合、$\overline{K} \le_m K$ by @prop:rice-transitive となるため、$\overline{K}$ は c.e になります。 by @prop:cenum-union、対@prop:cenum-k-ce。 $\overline{K} \le_m K$のケースも同様です。

::: figure fig:tdeg-m-degrees {fig=f5-tdeg-m-degrees width=0.85}
数 m 度。$\deg_m(A)$ から $A \le_m B$ の場合は $\deg_m(B)$ までの矢印。推移性によって他の矢印からたどる矢印は省略されます。 $\emptyset$ と $\mathbb{N}$ の度合いは最下位にあり、比較できません。偶数は他の決定可能なセットを表します。 $K$ と $\overline{K}$ は比較できません。$K \oplus \overline{K}$ はそれらの結合であり、$\mathrm{Tot}$ は @thm:ahier-tot によってそれらすべての上にあります。
:::

::: check chk:tdeg-m-degrees
1. $\{ 0 \}$ m は偶数の集合に相当しますか?
2. $K \oplus \overline{K}$ は c.e.ですか?
3. @prop:tdeg-m-order のパート 3 に $B \ne \emptyset, \mathbb{N}$ が必要なのはなぜですか?
:::
