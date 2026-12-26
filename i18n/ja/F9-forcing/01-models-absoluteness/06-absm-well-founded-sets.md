---
title: 十分に根拠のあるセット
---

ここでセクション 1.2 の方法を使用して、他の公理が矛盾しない限り、基礎の公理が矛盾を引き起こすことはできないことを示します。このセクションでは、基礎の公理を使用せずに ZF で作業します。私たちが言わない限り、選択は使用されません。

## ステージ外のセット

基礎がなければ、$x$ と $x = \{x\}$ のセットが存在する可能性があります。その唯一の要素は $x$ 自体です。そのランクを探します。$\operatorname{rank}(x)$ は各要素のランクよりも大きい最小順序であるため、$\operatorname{rank}(x)$ よりも大きくなります。したがって、$x$ にはランクがなく、$V_\alpha$ にはステージがありません。公理は、そのような $x$ が存在することを否定しません。ガイド付き証明は @exr:absm-quine-atom です。

ステージ $V_\alpha$ は、順序数 (@def:cum-stage) の再帰によって定義されます。順順序数は、$\in$ によって適切に順序付けされた推移的なセットとして F3 で定義されます。したがって、順順序数、順順序数の再帰、および段階の理論には基礎が必要ありません。あるステージにあるセットのステージ上の事実と @prop:cum-stage-transitive および @prop:cum-rank-properties のランクにも同じことが当てはまります。

::: definition def:absm-wf (十分に根拠のある集合のクラス)
$\mathrm{WF}$ を、順序数 $\alpha$ の $x \in V_\alpha$ などのすべてのセット $x$ のクラスとする。 $\mathrm{WF}$ の要素は *十分に根拠のあるセット* です。
:::

基礎の公理によれば、$\mathrm{WF}$ がすべてです。F3 は、そこから $\mathbf{V} = \mathrm{WF}$ を証明します (@thm:cum-foundation-hierarchy)。

::: lemma lem:absm-wf ($\mathrm{WF}$ の要素とサブセット)
1. $\mathrm{WF}$ は推移的であり、すべての順序数が含まれます。
2. セット $x$ が $\mathrm{WF}$ のサブセットである場合、$x \in \mathrm{WF}$。
3. 関係 $\in$ が $\{x\} \cup \operatorname{TC}(x)$ で十分に根拠がある場合に限り、セット $x$ は $\mathrm{WF}$ に含まれます。
:::

::: proof
*パート 1.* 各 $V_\alpha$ は推移的であるため、それらの結合も推移的です。 $\alpha$ のランクは $\alpha$ なので、$\alpha \in V_{\alpha + 1}$ になります。

*パート 2.* 置き換えると、$\{\operatorname{rank}(y) + 1 : y \in x\}$ は順序数のセットになります。 $\alpha$ をその最高値とします。次に、$y \in x$ ごとに $\operatorname{rank}(y) < \alpha$ になります。つまり、$x \subseteq V_\alpha$と$x \in V_{\alpha + 1}$です。

*パート 3.* $x \in \mathrm{WF}$ にしましょう。次に、パート 1 による $\{x\} \cup \operatorname{TC}(x) \subseteq \mathrm{WF}$ です。その空でないサブセット $X$ には、最低ランクの要素 $y$ があります。いいえ、$z \in X$ は、ランクが小さいため、$y$ の要素ではありません。したがって、$y$ は、$X$ の $\in$ 最小になります。逆に、$\in$ が $\{x\} \cup \operatorname{TC}(x)$ に基づいているものとし、$X$ を $\mathrm{WF}$ にはない要素のセットとする。 $X$ が空でない場合、$\in$ 最小要素 $y$ があります。 $y$ の各要素は $X$ ではなく $\operatorname{TC}(x)$ にあるため、$\mathrm{WF}$ にあります。パート 2 では、$y \in \mathrm{WF}$、これは矛盾しています。したがって、$X$ は空であり、$x \in \mathrm{WF}$ です。
:::

パート 3 では名前について説明します。セット $x = \{x\}$ の場合、$\{x\}$ 上の関係 $\in$ は十分に根拠がありません。 $a = \{b\}$ および $b = \{a\}$ と $a \ne b$ の場合、$\{a, b\}$ には最小要素がありません。

## WF ではすべての公理が真です

::: theorem thm:absm-wf (モデル $\mathrm{WF}$)
基礎の公理のない ZF は、ZF の各公理を $\mathrm{WF}$ に相対化して証明します。選択公理を理論に追加すると、$\mathrm{WF}$ でも選択公理が証明されます。
:::

セクション 1.2 の最初の意味では、これはスキーマです。$\mathrm{WF}$ はセットではありません。

::: proof
$\mathrm{WF}$ は推移的なクラスなので、@prop:absm-axiom-tests のテストを使用します。その命題のパート 2 ～ 6 と 8、パート 1 の拡張性、およびパート 7 の最初の文は、$\mathbf{V}$ では基礎を使用していません。これらは私たちが使用する部品です。いずれの場合も、必要なセットは $\mathrm{WF}$ のサブセットであるため、@lem:absm-wf のパート 2 による $\mathrm{WF}$ の要素になります。

$\mathrm{WF}$ は推移的であるため、*拡張性* が保持されます。

*基礎。* $x \in \mathrm{WF}$ を空ではないものとし、$y \in x$ のランクを最小のものとします。 $z \in y$なら$\operatorname{rank}(z) < \operatorname{rank}(y)$、つまり$z \notin x$。つまり$y \cap x = \emptyset$。

*分離* 集合 $A \in \mathrm{WF}$ のサブセットは、$\mathrm{WF}$ のサブセットです。

*ペアリングとユニオン。* $a, b, A \in \mathrm{WF}$ の場合、$\{a, b\}$ と $\bigcup A$ は $\mathrm{WF}$ のサブセットです。

*冪集合* $A \in \mathrm{WF}$にしてください。各 $x \subseteq A$ は $\mathrm{WF}$ のサブセットであるため、$\mathrm{WF}$ 内にあります。したがって、$\mathcal{P}(A)$ は $\mathrm{WF}$ のサブセットです。

*置換。* $A \in \mathrm{WF}$ とし、$\psi^{\mathrm{WF}}$ に各 $x \in A$ に対して 1 つの $y \in \mathrm{WF}$ を与えるとします。 $\mathbf{V}$での差し替えと分離により、この$y$のセット$B$が存在します。 $\mathrm{WF}$ のサブセットです。

*Infinity.* $\omega \in \mathrm{WF}$。$\mathrm{WF}$ にはすべての順序数が含まれます。

*Choice.* $A \in \mathrm{WF}$ を空でないセットのセットとし、$f$ を $A$ の選択関数とします。その要素は、$(X, f(X))$ と $X \in \mathrm{WF}$ および $f(X) \in \mathrm{WF}$ のペアです。ペアリングの手順では、2回使用して、$\mathrm{WF}$にあります。つまり$f \subseteq \mathrm{WF}$。
:::

::: corollary cor:absm-foundation-consistent (ファンデーションは無害です)
基礎の公理を持たない ZF が矛盾しない場合、ZF は矛盾します。基礎公理のない ZFC が一貫している場合、ZFC は一貫しています。
:::

::: proof
@thm:absm-relative-consistencyを適用します。最初の主張では、$S$ は ZF、$T$ は根拠のない ZF、$N$ は $\mathrm{WF}$ です。 $T$ は、$\emptyset \in V_1$ 以来、$\mathrm{WF}$ が空ではないことを証明します。 @thm:absm-wfにより、$T$は$\mathrm{WF}$における$S$の各公理を証明します。 2 番目の主張は同じですが、両方の理論に選択肢が追加されています。
:::

第 2 章と第 3 章では、クラス $\mathbf{L}$ が $\mathrm{WF}$ の代わりになります。次のセクションからは、F3 と同様に再び基礎を想定し、次に $\mathbf{V} = \mathrm{WF}$ を想定します。

::: check chk:absm-well-founded-sets
1. $a = \{b\}$ と $b = \{a\}$ を $a \ne b$ にします。 $\mathrm{WF}$ には、$a$、$\{a, 1\}$、$\emptyset$、$a \cap b$ のどのセットが含まれますか?
2. @thm:absm-wf の証明は、置換の手順以外に、$\mathbf{V}$ のどこで置換を使用しますか?
3. 必然的に、$\mathrm{WF}$ の代わりにセット $V_\alpha$ を使用できないのはなぜですか?
:::
