---
title: 追加
---

自然数の場合、$m + n$ は、$m$ の後にさらに $n$ ステップカウントした結果です。制限ステップがその前のステップの最高値を取る場合、同じ考え方が順序数にも当てはまります。このセクションでは、再帰による定義を示し、和が次々に配置される整った順序の順序タイプであることを示し、加算の法則を証明します。

## 定義

順序数 $\alpha$ を修正します。第 3 章の後続の $\beta + 1 = \beta \cup \{\beta\}$ はカウントの最初のステップです。 $\beta$ を $\alpha$ に追加するには、$\alpha$ の後に $\beta$ の手順を実行します。

::: definition def:oar-addition (序数加算)
順序数 $\alpha$ と $\beta$ の場合、合計 $\alpha + \beta$ は $\beta$ の再帰によって定義されます。

1. $\alpha + 0 = \alpha$;
2. $\alpha + (\beta + 1) = (\alpha + \beta) + 1$;
3. 極限順序数 $\lambda$ の場合は $\alpha + \lambda = \sup \{\alpha + \beta : \beta < \lambda\}$。

この演算は **順序加算** です。
:::

::: lean def:oar-addition
:::

3 つのケースは @prop:wo-three-kinds のケースであり、第 4 章の再帰定理 @thm:tfr-recursion により、各 $\alpha$ に固有のクラス関数 $\beta \mapsto \alpha + \beta$ が与えられます。ケース 3 では、集合 $\{\alpha + \beta : \beta < \lambda\}$ は置換によって存在し、その最高値は @prop:wo-sup によるその和集合です。ケース 2 の $\beta = 0$ は $\alpha + 1 = \alpha \cup \{\alpha\}$ となるため、新しい表記は古い表記と一致します。

自然数の場合、ケース 1 とケース 2 は、第 11 章の F1 の再帰であるため、$m + n$ が通常の合計になります。ケース3は新規です。それは与える

$$
1 + \omega = \sup \{1 + n : n < \omega\} = \sup \{1, 2, 3, \dots\} = \omega。
$$

ただし、$\omega + 1$ は $\omega$ の後継であり、$\omega$ よりも大きいです。したがって、$1 + \omega \ne \omega + 1$、および加算は可換ではありません。

## 注文タイプとしての合計

再帰は帰納法による証明には適していますが、合計がどのようなものかを隠してしまいます。注文タイプはイメージを与えます。

::: definition def:oar-ordered-sum (注文金額)
$(A, <_A)$ と $(B, <_B)$ を線形次数とします。それらの *順序付けされた合計* $A \oplus B$ はセット $(\{0\} \times A) \cup (\{1\} \times B)$ であり、最初の部分の各要素が 2 番目の部分の各要素の前に来るように順序付けされ、各部分は独自の順序を維持します。
:::

::: lean def:oar-ordered-sum
:::

$A \oplus B$ は、$A$ のコピーの後に $B$ のコピーが続いたものと考えることができます。ラベル 0 と 1 は、$A$ と $B$ が要素を共有する場合にも、2 つのコピーを切り離します。 $A$ と $B$ が順序どおりであれば、$A \oplus B$ も順序通りです。空でないサブセットは最初の部分と一致するかどうかに関係なく、その最小要素は $A$ または $B$ のその部分の最小要素です。

型に関する 2 つの補題が最初に来ます。どちらも @sec:wo-segments の事実を使用します。

::: lemma lem:oar-embed (埋め込みは型を下げません)
$A$ と $B$ が順序良く、$f : A \to B$ が増加しているとします。続いて$\operatorname{type}(A) \le \operatorname{type}(B)$。
:::

::: proof
そうでない場合は、$\operatorname{type}(B) < \operatorname{type}(A)$ となり、@thm:wo-comparison により、セグメント $A_a$ 上での $B$ の同型写像 $g$ が存在します。マップ$g \circ f : A \to A$が増えているので、@lem:wo-increasingによる$g(f(a)) \ge a$。でも、$g(f(a)) \in A_a$だから、$g(f(a)) < a$。これは矛盾です。
:::

::: lean lem:oar-embed
:::

::: lemma lem:oar-union (セグメントの結合)
$W$ を整数順序とし、$S$ を $W$ の空でない初期セグメントの集合とし、その和集合が $W$ であるとします。続いて$\operatorname{type}(W) = \sup \{\operatorname{type}(I) : I \in S\}$。
:::

::: proof
$\gamma$ を最高値とします。各 $I \in S$ は $W$ のサブセットであるため、$\operatorname{type}(I) \le \operatorname{type}(W)$ と @lem:oar-embed、および $\gamma \le \operatorname{type}(W)$ になります。他の方法では、$f_I$ をその型に対する $I$ の同型写像とします。 $I \subseteq J$ の場合、$I$ に制限された $f_J$ は、@prop:wo-ordinal-elements による順序数である $\operatorname{type}(J)$ の初期セグメントに対する $I$ の同型写像です。したがって、@prop:wo-iso-unique による $f_I$ に相当します。したがって、マップ $f_I$ は、それらのうち 2 つが定義されている場所で一致し、それらの結合は、$W$ から $\gamma$ への増加マップ $f$ になります。 @lem:oar-embed、$\operatorname{type}(W) \le \gamma$による。
:::

::: lean lem:oar-union
:::

::: proposition prop:oar-add-type (注文タイプとしての合計)
正常な注文の $A$ および $B$ の場合、

$$
\operatorname{type}(A \oplus B) = \operatorname{type}(A) + \operatorname{type}(B)。
$$ {#eq:oar-add-type}
:::

::: proof
整次の型は同型では変化せず、$A$ と $B$ が変化する場合、$A \oplus B$ は同型までしか変化しません。したがって、順序数 $\alpha$ および $\beta$ に対して $\operatorname{type}(\alpha \oplus \beta) = \alpha + \beta$ であることを証明すれば十分です。 $\beta$、@thm:tfr-inductionでは誘導を使用します。

1. $\beta = 0$ の場合、オーダー $\alpha \oplus 0$ は $\alpha = \alpha + 0$ タイプの $\alpha$ のコピーです。
2. 命令 $\alpha \oplus (\beta + 1)$ は、すべてを終えると $\alpha \oplus \beta$ にもう 1 つのポイント $(1, \beta)$ が加わります。 $\alpha \oplus \beta$ のタイプが $\alpha + \beta$ の場合、新しい注文のタイプは $(\alpha + \beta) + 1$、つまり $\alpha + (\beta + 1)$ になります。
3. $\lambda$を限界とする。各 $\beta < \lambda$ について、セット $\alpha \oplus \beta$ は $\alpha \oplus \lambda$ の初期セグメントであり、$\lambda$ の各要素は $\beta < \lambda$ にあるため、これらのセグメントの結合は $\alpha \oplus \lambda$ になります。 @lem:oar-union と仮説 $\operatorname{type}(\alpha \oplus \lambda) = \sup \{\alpha + \beta : \beta < \lambda\} = \alpha + \lambda$ による。
:::

::: lean prop:oar-add-type
:::

$1 + \omega = \omega$ に写真があります。 $1 \oplus \omega$ の順序は 1 ポイントで、その後に $\omega$ のコピーが続きます。これも最初のポイントがあり、最後のポイントがなく、各ポイントに次のポイントがある一連のポイントであり、$\omega$ のコピーです。注文 $\omega \oplus 1$ は、$\omega$ のコピーで、すべての後に 1 つのポイントが付いています。そのポイントの下には無限に多くのポイントがあるため、順序は $\omega$ のコピーではありません。 @fig:oar-one-plus-omega は両方を示します。

::: figure fig:oar-one-plus-omega {fig=f3-oar-one-plus-omega width=0.9}
合計は $1 + \omega$ と $\omega + 1$ です。最初の行では、新しい点 (塗りつぶし) が $\omega$ のコピーの前にあり、行全体が再び $\omega$ のコピーになります。 2 行目では、新しい点は $\omega$ のすべての後にあり、自然数が到達しない場所にあります。
:::

::: example ex:oar-sums (少額)
1. 自然数 $n$ の場合、同じ図から、合計 $n + \omega$ は $\omega$ です。$\omega$ のコピーの前の $n$ 点は、$\omega$ のコピーを与えます。
2. 順序数 $\omega + \omega$ は、$\omega$ の 2 つのコピーを順番に並べたタイプです。これは、@ex:wo-order-types のパート 3 のオーダー $\{0, 1\} \times \mathbb{N}$ で、タイプ第 3 章の名前は $\omega \cdot 2$ です。 @sec:oar-multiplication は、$\omega \cdot 2 = \omega + \omega$ が真の方程式であることを示しています。
3. 合計 $(\omega + 1) + \omega$ は、$\omega$ のコピー、1 点、および $\omega$ の 2 番目のコピーです。単一のポイントと 2 番目のコピーを合わせて $1 + \omega = \omega$ を形成するため、合計は $\omega + \omega$ になります。これは、次に証明される結合性からも導き出されます: $(\omega + 1) + \omega = \omega + (1 + \omega) = \omega + \omega$。
:::

## 足し算の法則

::: proposition prop:oar-add-laws (足し算の法則)
すべての順序数 $\alpha$、$\beta$、および $\gamma$ の場合:

1. $0 + \alpha = \alpha$;
2. $(\alpha + \beta) + \gamma = \alpha + (\beta + \gamma)$;
3. $\beta < \gamma$の場合は$\alpha + \beta < \alpha + \gamma$。
4. $\alpha + \beta = \alpha + \gamma$の場合、$\beta = \gamma$（左キャンセル）。
5. $\beta \le \gamma$の場合は$\beta + \alpha \le \gamma + \alpha$。
6. $\alpha \le \alpha + \beta$ および $\beta \le \alpha + \beta$;
7. 空ではない順序数の集合 $S$ の場合、$\alpha + \sup S = \sup \{\alpha + \beta : \beta \in S\}$。
:::

::: proof
全体を通して @prop:oar-add-type を使用します。

1. 注文 $0 \oplus \alpha$ は $\alpha$ のコピーです。
2. 両面とも、$\alpha$のコピー、次に$\beta$のコピー、次に$\gamma$のコピーというタイプです。 3 つのコピーをそれぞれ自身と一致させるマップは、$(\alpha \oplus \beta) \oplus \gamma$ から $\alpha \oplus (\beta \oplus \gamma)$ への同型写像です。
3. $\beta < \gamma$ の場合、$\beta = \gamma_\beta$ は $\gamma$ の適切なセグメントであるため、$\alpha \oplus \beta$ は $(1, \beta)$ の下の $\alpha \oplus \gamma$ の適切なセグメントになります。 @prop:wo-no-segment-iso により、整次数はその適切なセグメントの 1 つと同型ではないため、2 つのタイプは異なり、@lem:oar-embed により、より小さい次数の方が小さいタイプになります。
4. $\beta \ne \gamma$ の場合、1 が小さいため、パート 3 では $\alpha + \beta \ne \alpha + \gamma$ が得られます。
5. 最初のコピーの包含 $\beta \subseteq \gamma$ と 2 番目のコピーの同一性であるマップは、$\beta \oplus \alpha$ から $\gamma \oplus \alpha$ への増加マップです。 @lem:oar-embedを適用します。
6. 最初のコピーは $\alpha \oplus \beta$ のセグメントであり、2 番目のコピーはサブセットです。それぞれに@lem:oar-embedを適用します。
7. $S$ に最大の要素 $\delta$ がある場合、パート 3 により、両側は $\alpha + \delta$ になります。そうでない場合、$\lambda = \sup S$ は極限順序であり、$S$ には含まれず、各 $\beta < \lambda$ は $S$ の一部の要素よりも下になります。パート 3 では、セット $\{\alpha + \beta : \beta < \lambda\}$ と $\{\alpha + \beta : \beta \in S\}$ は同じ上限を持ち、したがって同じ上限 (定義によれば $\alpha + \lambda$) を持ちます。
:::

::: lean prop:oar-add-laws
:::

パート 3 では、$\beta \mapsto \alpha + \beta$ が厳密に増加していると述べており、パート 7 では、それが継続的であると述べています。第 4 章の言葉を借りれば、それは通常の機能 (@def:tfr-normal) です。パート 5 はパート 3 よりも弱いです。厳密にすることはできません: $0 < 1$ ですが、$0 + \omega = 1 + \omega$ です。したがって、権利のキャンセルもありません。

::: check chk:oar-addition
1. $2 + \omega$、$\omega + 2$、および $(\omega + 2) + \omega$ を計算します。
2. 順序数 $\alpha \ne \beta$ と $\alpha + \omega = \beta + \omega$ を求めます。どちらも自然数とは異なります。
3. @fig:oar-one-plus-omega のように、$[0, 1]$ の点として注文 $\omega \oplus \omega$ を描画します。最初の点を除いて、そのすぐ下に点がない点はどれですか?
:::
