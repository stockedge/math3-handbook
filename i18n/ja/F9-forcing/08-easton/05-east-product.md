---
title: イーストン製品
---

今、私たちは同時に多くの枢機卿を連れて行きます。まず、計画とは何なのかを正確に説明します。

::: definition def:east-function (イーストン関数)
**Easton 関数** は、次のプロパティを持つ関数 $E$ です。

- $E$ のドメインは無限の正規基数のセットであり、$E$ の値は基数です。
- $\kappa \le \mu$ がドメイン内にある場合は、$E(\kappa) \le E(\mu)$。
- $\kappa \in \operatorname{dom}(E)$ごとに$\operatorname{cf}(E(\kappa)) > \kappa$。
:::

3 番目のプロパティは $E(\kappa) > \kappa$ を意味します。 $M$ を強制法すると、$E \in M$ が取られ、定義のすべての単語は $M$ で意味されます。セクション 8.1 のリスト $(3, 5, 5, 7)$ は、ドメイン $\{\aleph_0, \aleph_1, \aleph_2, \aleph_3\}$ と値 $\aleph_3, \aleph_5, \aleph_5, \aleph_7$ を持つ Easton 関数です。

ドメイン内の各 $\kappa$ について、$2^\kappa = E(\kappa)$ を作成するポセットがわかっています。私たちはこれらすべてのポーズの結果を求めています。 2 つの基数の場合、条件はペアです。無限に多くの基数がある場合、条件が何かを言える箇所の数を決定する必要があります。イーストンの答えは場所によって異なる。

::: definition def:east-product (イーストン製品)
$E$ を Easton 関数とします。 *Easton 製品* $\mathbb{P}_E$ は、これらのプロパティを持つすべての関数 $p$ のセットです。

- $\kappa \in \operatorname{dom}(p)$ ごとに $\operatorname{dom}(p) \subseteq \operatorname{dom}(E)$、および $p(\kappa) \in \operatorname{Fn}(E(\kappa) \times \kappa, 2, \kappa)$。
- 通常の枢機卿 $\theta$ ごとに $|\operatorname{dom}(p) \cap \theta| < \theta$。

順序は、$\operatorname{dom}(p) \supseteq \operatorname{dom}(q)$ の場合は $p \le q$、$\kappa \in \operatorname{dom}(q)$ ごとに $p(\kappa) \supseteq q(\kappa)$ です。セットの $\operatorname{dom}(p)$ は $p$ のサポートです。 2 番目の条件を満たす通常の基数のセットは、**イーストン サポート**と呼ばれます。
:::

最大の条件は空関数です。 $\kappa \notin \operatorname{dom}(p)$ の場合、$p$ は $\kappa$ のサブセットについては何も言いません。つまり、$p(\kappa) = \emptyset$と同じ意味になります。

::: example ex:east-condition (どのサポートが許可されますか?)
$\operatorname{dom}(E)$ を十分に大きな基数以下のすべての通常の基数のセットとし、$X \subseteq \operatorname{dom}(E)$ とします。 $X$ が Easton サポートになるのはいつですか?通常のカージナルス $\theta$ を順番に見ていきます。

- $\theta = \omega$。 $\omega$ 以下に無限基数はないので、$X \cap \omega = \emptyset$ になります。
- $\theta = \aleph_{\alpha + 1}$。 $\theta$ の下の無限基数は、$\aleph_\beta$ と $\beta \le \alpha$ です。そのうちの$|\alpha + 1| \le \aleph_\alpha$があります。したがって、$|X \cap \theta| < \theta$ は各 $X$ に対して true です。
- $\theta$ は、数えられない通常の制限基数です。 $\theta$ の下には $\theta$ の通常の枢機卿があります。ここで、条件は次のようになります。$X \cap \theta$ のサイズは $\theta$ より小さくなければなりません。 $\theta$ は正規であるため、これは、$X \cap \theta$ が $\theta$ で制限されている場合にのみ当てはまります。

したがって、$X = \{\aleph_n : n \in \omega\}$ は許可され、すべての $\aleph_{\alpha + 1}$ と $\alpha < \omega_1$ のセットも許可されます。 $\theta \le \sup \operatorname{dom}(E)$ を満たす不可算規則制限基数 $\theta$ がない場合、各条件はすべての場所で発言できます。 GCH は、不可算の各通常の制限基数をアクセス不能にします。これは、それが強力な制限基数になるためです。したがって、GCH では、サポート条件はアクセスできない基数 (@fig:east-support) についてのみ言及します。
:::

::: figure fig:east-support {fig=f9-east-support width=0.92}
イーストン商品の状態です。列は通常の枢機卿で、暗い部分は $p(\kappa)$ という駒です。アクセスできない基数 $\theta_0$ および $\theta_1$ の下ではサポートが制限されているため、それぞれの前に空のストレッチが来ます。 $\theta_0$ 自体の状態は再び話すことができます。
:::

## 製品をカットする

イーストンの補題には 2 つの要素の積が必要です。通常の $\lambda$ ごとに、$\lambda$ で $\mathbb{P}_E$ をカットします。 $p \in \mathbb{P}_E$ の場合、$p^{\le \lambda}$ を基数 $\kappa \le \lambda$ に対する $p$ の制限とし、$p^{> \lambda}$ を基数 $\kappa > \lambda$ に対する制限とします。しましょう
$$ \mathbb{P}_E^{\le \lambda} = \{p \in \mathbb{P}_E : \operatorname{dom}(p) \subseteq \lambda \cup \{\lambda\}\}, \qquad \mathbb{P}_E^{> \lambda} = \{p \in \mathbb{P}_E : \operatorname{dom}(p) \cap (\lambda \cup \{\lambda\}) = \emptyset\} . $$
$\lambda$(@fig:east-split)の下部と上部です。座標 $\lambda$ は下部に属します。

::: lemma lem:east-split (λで切断)
GCH を true、$E$ を Easton 関数、$\lambda$ を無限の正規基数とします。

1. マップ $p \mapsto (p^{\le \lambda}, p^{> \lambda})$ は、$\mathbb{P}_E$ から $\mathbb{P}_E^{\le \lambda} \times \mathbb{P}_E^{> \lambda}$ への同型写像です。
2. $\mathbb{P}_E^{> \lambda}$ は $\lambda^+$ クローズです。
3. $\mathbb{P}_E^{\le \lambda}$ には $\lambda^+$ チェーン条件があります。
:::

::: proof
*パート 1.* 逆マップは $(p, q) \mapsto p \cup q$ です。関数 $p \cup q$ はサポート条件を満たします。これは、$\theta$ より小さいサイズの 2 つのセットの和集合が、無限基数 $\theta$ ごとに $\theta$ より小さいサイズを持つためです。どちらのマップも順序を維持します。

*パート 2.* $(p_\xi)_{\xi < \beta}$ を $\beta < \lambda^+$ の上部の減少シーケンスとします。各座標で和集合をとります。 $q$ にドメイン $\bigcup_{\xi < \beta} \operatorname{dom}(p_\xi)$ があり、$q(\kappa)$ が $\xi$ 全体にわたる $p_\xi(\kappa)$ と $\kappa \in \operatorname{dom}(p_\xi)$ の結合であるとします。 $q$ が条件であることを確認します。

- *座標* $\kappa \in \operatorname{dom}(q)$ にしましょう。集合 $p_\xi(\kappa)$ が増えるので、$q(\kappa)$ が関数になります。これは、サイズが $\kappa$ より小さい最大 $\lambda$ セットの結合です。 $\kappa > \lambda$がレギュラーなので$|q(\kappa)| < \kappa$。
- *サポート* $\theta$ をレギュラーにしましょう。 $\theta \le \lambda$の場合は$\operatorname{dom}(q) \cap \theta = \emptyset$。 $\theta > \lambda$ の場合、$\operatorname{dom}(q) \cap \theta$ は、最大でも $\theta$ より小さいサイズの $\lambda$ セットの和集合です。 $\theta$ は正規であるため、そのサイズは $\theta$ より小さくなります。

したがって、$q$ は上部にあり、シーケンスの下限になります。

*その 3.* 下部の条件 $p$ を 1 つの関数として記述します。 $I$ を、$\kappa \in \operatorname{dom}(E)$、$\kappa \le \lambda$、$\alpha < E(\kappa)$、$\xi < \kappa$ を含むすべてのトリプル $(\kappa, \alpha, \xi)$ のセットとします。これが定義されている場合は常に、$\hat p$ を $\hat p(\kappa, \alpha, \xi) = p(\kappa)(\alpha, \xi)$ を持つ関数とします。

$|\hat p| < \lambda$ を示します。座標 $\lambda$ の部品は $p(\lambda)$ であり、サイズは $\lambda$ より小さくなります。 $\lambda$ の下には、$\theta = \lambda$ のサポート条件により、$|\operatorname{dom}(p) \cap \lambda| < \lambda$ 座標 $\kappa$ があります。それぞれのセットは、$\kappa$ よりも小さい、つまり $\lambda$ よりも小さいサイズのセット $p(\kappa)$ を提供します。 $\lambda$ は正規であるため、$\lambda$ 未満のサイズの $\lambda$ 未満の集合の和集合は、$\lambda$ 未満のサイズになります。ということで$\hat p \in \operatorname{Fn}(I, 2, \lambda)$。

$\hat p \cup \hat q$ が関数の場合、$p$ と $q$ は互換性があります。条件 $r$ と $r(\kappa) = p(\kappa) \cup q(\kappa)$ は両方を下回ります。 (2 つのうちの一方が定義されていない場合は、もう一方を採用します。) したがって、$p$ と $q$ に互換性がない場合、$\hat p$ と $\hat q$ は $\operatorname{Fn}(I, 2, \lambda)$ では互換性がありません。下部のアンチチェーンは、$\operatorname{Fn}(I, 2, \lambda)$ に同じサイズのアンチチェーンを与えます。 @cor:pcar-fn では、このサイズは最大でも $2^{<\lambda}$、GCH では $2^{<\lambda} = \lambda$ です。
:::

パート3には$\lambda$の3種類があります。 $\lambda = \omega$ の場合、座標は最大 1 つであり、後続の枢機卿の場合、サポート条件は仕事を与えません。アクセスできない $\lambda$ の場合、この条件により $\hat p$ が小さくなります。 @cor:pcar-fn の背後には Δ システムの補題があり、それには $\lambda^{<\lambda} = \lambda$ が必要です。ここは地上モデルのGCHが使われるところです。

::: figure fig:east-split {fig=f9-east-split width=0.92}
製品$\mathbb{P}_E$は$\lambda$でカットされています。下部の座標は $\kappa \le \lambda$ で、その条件のサイズは $\lambda$ より小さいです。 $\lambda^+$-ccが付いています。上部は座標 $\kappa > \lambda$ を持ち、$\lambda^+$ で閉じています。 $M[G]$ の $\lambda$ のすべてのサブセットは下部から来ています。
:::

::: example ex:east-full-support (なぜフルサポートしないのでしょうか？)
すべてのセット $X \subseteq \operatorname{dom}(E)$ をサポートとして許可するとします。この場合、補題のパート 2 は依然として真です。パート3はどうなるのでしょうか？

GCH を true、$\theta$ を最初のアクセスできない基数とし、すべての通常の $\kappa < \theta$ を $E(\kappa) = \kappa^{++}$ とします。次に、$\operatorname{dom}(E)$ には $\theta$ 要素があります。各 $d : \operatorname{dom}(E) \to 2$ について、$p_d$ を次の関数とします。
$$ p_d(\kappa) = \{((0, 0), d(\kappa))\} \quad \text{for all } \kappa \in \operatorname{dom}(E) . $$
したがって、$p_d$ は各座標で 1 ビットを示します。 $d \ne e$ の場合、$d(\kappa) \ne e(\kappa)$ を含む $\kappa$ があり、そこで $p_d$ と $p_e$ が矛盾します。したがって、$p_d$ はサイズ $2^\theta = \theta^+$ のアンチチェーンを形成します。完全サポートの製品には $\theta^+$ チェーン条件がなく、パート 3 は $\lambda = \theta$ で失敗します。これは枢機卿が失われたことを示すものではありません。これは、私たちの証明では $\theta^+$ を保護する方法がないことを示しています。
:::

::: check chk:east-product
1. $E$ にドメイン $\{\aleph_0, \aleph_1\}$ と値 $\aleph_3$ および $\aleph_5$ を持たせます。セクション 8.3 のポーズセットを使用して $\mathbb{P}_E$ を説明します。
2. すべての $n \ge 1$ の $E(\aleph_n) = \aleph_\omega$ は Easton 関数ですか? $E(\aleph_n) = \aleph_{\omega_n}$ですか？
3. すべての $n$ を $E(\aleph_n) = \aleph_{n + 2}$ とします。 $\aleph_1$に下部を記述します。チェーンの状態はどれですか?
4. 補助定理で座標 $\lambda$ が上部ではなく下部に配置されるのはなぜですか?
:::
