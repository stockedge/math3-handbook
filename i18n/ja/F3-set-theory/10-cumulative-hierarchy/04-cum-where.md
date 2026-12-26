---
title: どこに何が住んでいるのか
---

各セットにはランクがあるため、セットとしてコード化された数学の各オブジェクトは、ある段階で存在します。日常的な数学の対象は低段階に存在します。それらを見つけるために、2 つの事実を使用します。 $n$ より下のランクの有限セットのセットは、高々 $n$ のランクのセットであり、ペアは 2 つの座標のうち大きい方の 2 つ上のランクを持ちます。

*ペアのランク* $a$、$b$は$\rho = \max(\operatorname{rank}(a), \operatorname{rank}(b))$とセットとさせて頂きます。 @def:zrel-kuratowski-pair の Kuratowski ペア $(a, b) = \{\{a\}, \{a, b\}\}$ のランクは $\rho + 2$ です。 @prop:cum-rank-properties、パート 3 までに、セット $\{a, b\}$ のランクは $\rho + 1$、セット $\{a\}$ のランクは最高 $\rho + 1$、ペアのランクは $\rho + 2$ です。

*自然数* 各 $n \in \omega$ には、@prop:cum-rank-properties、パート 4 によるランク $n$ があります。したがって、$V_\omega$ には各自然数と $\omega \subseteq V_\omega$ が含まれます。セット$\omega$にはランク$\omega$、$\omega \in V_{\omega + 1}$があります。

*整数。* セクション 2.7 では、$\omega \times \omega$ の商として $\mathbb{Z}$ を作成しました。自然数のペアは有限のランクを持ちます。整数は、固定差 $m - n$ を持つペア $(m, n)$ のクラスであり、無制限の有限ランクのペアの無限セットです。したがって、各整数のランクは $\omega$ であり、$\mathbb{Z}$ のランクは $\omega + 1$ です。

*有理数と実数* 整数のペアのランクは $\omega + 2$ であるため、そのようなペアのクラスである有理数のランクは $\omega + 3$ であり、$\mathbb{Q}$ のランクは $\omega + 4$ です。実数はカット、有理数のセットであるため、ランク $\omega + 4$ があり、$\mathbb{R}$ のランクは $\omega + 5$ になります。次に、$\mathbb{R} \in V_{\omega + 6}$、$\mathcal{P}(\mathbb{R})$ のランクは $\omega + 6$ です。 $\mathbb{R}$ から $\mathbb{R}$ までの関数は実数のペアの集合であるため、ランクは $\omega + 7$ になります。

正確な数値はコーディングによって異なり、別のコーディングでは別の小さな数値が得られます。 @fig:cum-where は、これらのセットを階層に配置します。解析と代数のほとんどは $V_{\omega + \omega}$ ステージの下にあります。

::: figure fig:cum-where {fig=f3-cum-where width=0.75}
いくつかの数学セットが存在する場所。自然数は$V_\omega$にあります。セット $\omega$ は $V_{\omega + 1}$ に、セット $\mathbb{R}$ は $V_{\omega + 6}$ に、そして $\mathcal{P}(\mathbb{R})$ は $V_{\omega + 7}$ に最初に表示されます。それらはすべてステージ $V_{\omega + \omega}$ の下にあります。
:::

ステージには ZFC がどれくらい含まれますか?式 $\varphi$ は、$\varphi^M$ と書かれたクラス $M$ で *true* になります。各量化子 $\exists y$ および $\forall y$ が $\exists y \in M$ および $\forall y \in M$ として読み取られる場合に true になります。クラス $M$ は、$M$ で各公理が真である場合の公理のリストの *モデル* です。 1908 年の Zermelo の公理は、そのまま ZFC の公理です。ゼルメロが1930年にやったように、私たちはそれらに基礎を加えます。

::: proposition prop:cum-zermelo-model (ツェルメロの公理のモデル)
$\lambda > \omega$ を極限順序数とします。すると、$V_\lambda$ は置換を除く ZFC のすべての公理のモデルになります。ステージ$V_{\omega + \omega}$は交換用モデルではありません。
:::

::: proof
公理を見ていきます。拡張性と基礎は各推移的セットに当てはまります。$V_\lambda$ は推移的であるため、$V_\lambda$ の同じメンバーを持つ $V_\lambda$ の 2 つのメンバーは同じメンバーを持ちます。

分離: $x \in V_\lambda$ と $y \subseteq x$ の場合、$\operatorname{rank}(y) \le \operatorname{rank}(x) < \lambda$、つまり $y \in V_\lambda$。ペアリング、ユニオン、および冪集合: @prop:cum-rank-properties によると、セット $\{x, y\}$、$\bigcup x$、および $\mathcal{P}(x)$ のランクは最大で $\max(\operatorname{rank}(x), \operatorname{rank}(y)) + 1$、$\operatorname{rank}(x)$、および $\operatorname{rank}(x) + 1$ になります。 $\lambda$ が制限であるため、それぞれは $\lambda$ を下回ります。インフィニティ：$\omega \in V_{\omega + 1} \subseteq V_\lambda$。 Choice: $x \in V_\lambda$ の選択関数は、$x$ のメンバーとそのメンバーのメンバーのペアのセットです。したがって、そのランクは最大でも $\operatorname{rank}(x) + 2$ で、$V_\lambda$ になります。

交換の場合は$\lambda = \omega + \omega$とさせて頂きます。各順序数 $\omega + n$ は、@prop:cum-rank-properties パート 4 による $V_{\omega + \omega}$ にあります。マップ $n \mapsto \omega + n$ は、量化子の範囲が $V_{\omega + \omega}$ にわたる式によって定義されます。範囲は $\{\omega + n : n \in \omega\}$ で、ランクは $\omega + \omega$ なので、$V_{\omega + \omega}$ には含まれません。
:::

ZFC では、置換によって $\{\omega + n : n \in \omega\}$ が集合であることが証明され、したがって $\omega + \omega$ が存在することが証明されます。ツェルメロの公理はそれを証明していません。置き換えがなければ、フォン・ノイマンの通常の $\omega + \omega$ は存在せず、ステージ $V_{\omega + \omega}$ も存在しません。

::: check chk:cum-where
1. $(\omega, 3)$ ペアのランクは何ですか?
2. $\mathbb{R} \times \mathbb{R}$は$V_{\omega + 7}$にありますか？
3. $V_{\omega + 2}$ はべき乗集合公理のモデルですか? @prop:cum-zermelo-model の証明のどの部分が失敗しますか?
:::
