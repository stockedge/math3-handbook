---
title: ケイリーの定理再び
---

2 つの古い結果では、セットで構成される構造の中に構造が配置されています。ケイリーの定理は、グループを順列のグループの中に置きます。ポセットは、それ自体のサブセットの内部に入り、包含によって順序付けされます。このセクションでは、両方の結果をカテゴリの言語で読み取り、同じことがすべてのカテゴリで機能するかどうかを尋ねます。

## グループ

$G$ をグループとします。 $g \in G$ の場合、左側の乗算 $\lambda_g \colon G \to G$ は $h \mapsto g h$ です。 Cayley の定理 (A3、@thm:act-cayley) は、$g \mapsto \lambda_g$ が $G$ から $G$ の全単射の群 $S_G$ への単射準同型であることを示しています。 $\lambda_g \lambda_k (h) = g k h = \lambda_{gk}(h)$ からは準同型であり、$\lambda_g(1) = g$ からは単射です。 @fig:yon-cayley は、$S_3$ の 2 つの要素 $s$ および $t$ に対して $\lambda_s$ および $\lambda_t$ を描画します。

$g \mapsto \lambda_g$ の画像に正確な説明があります。 $k \in G$ の場合、$\rho_k \colon G \to G$ を正しい乗算 $h \mapsto h k$ とします。

::: theorem thm:yon-cayley (ケイリーの定理、正確な形式)
$G$ をグループとします。全単射 $\sigma \colon G \to G$ は、すべての $k \in G$ に対して $\sigma \circ \rho_k = \rho_k \circ \sigma$、つまり一部の $g \in G$ に対して $\sigma = \lambda_g$ となるとき、すべての正しい乗算で可換です。続いて$g = \sigma(1)$。したがって、$G$ は、適切な乗算で可換となる $G$ の全単射のグループと同型です。
:::

::: proof
まず、$\lambda_g(h k) = g h k = \lambda_g(h) k$なので、$\lambda_g \circ \rho_k = \rho_k \circ \lambda_g$。逆に、$\sigma$ をすべての $\rho_k$ と通勤させ、$g = \sigma(1)$ にさせます。 $k \in G$ごとに、
$$ \sigma(k) = \sigma(\rho_k(1)) = \rho_k(\sigma(1)) = g k = \lambda_g(k) . $$
したがって、$\sigma = \lambda_g$、および $g$ は、$\sigma$ によって $\sigma(1)$ として決定されます。 Cayley の定理と組み合わせると、$g \mapsto \lambda_g$ は、この全単射のグループに対する $G$ からの同型写像になります。
:::

::: lean thm:yon-cayley
:::

正しい乗算はすべての要素に $1$ を運ぶため、証明では 1 つの値 $\sigma(1)$ から $\sigma$ が見つかります。このステップが米田補題の核心です。

## ポーズ

$(P, \le)$ をポセットとします。 $y \le x$ および $x \in D$ が $y \in D$ を暗黙的に示す場合、サブセット $D \subseteq P$ は *ダウンセット* です。 $x \in P$ の場合、セット $\mathord{\downarrow} x = \{ y \in P : y \le x \}$ はダウンセット、つまり $x$ のダウンセットです。

::: proposition prop:yon-down-sets (ダウンセット埋め込み)
$P$ をポセットとします。すべての $x, x' \in P$、$x \le x'$ の場合、正確に $\mathord{\downarrow} x \subseteq \mathord{\downarrow} x'$ になります。したがって、$x \mapsto \mathord{\downarrow} x$ は、$P$ からのポーズセットを $P$ のダウンセット内のイメージに包含順に並べた同型写像です。
:::

::: proof
$x \le x'$ にしましょう。 $y \le x$ の場合、推移性により $y \le x'$ となるため、$\mathord{\downarrow} x \subseteq \mathord{\downarrow} x'$ となります。逆に、$x \le x$ なので $x \in \mathord{\downarrow} x$ なので、$\mathord{\downarrow} x \subseteq \mathord{\downarrow} x'$ は $x \le x'$ になります。 $\mathord{\downarrow} x = \mathord{\downarrow} x'$ は $x \le x'$ と $x' \le x$ を与え、したがって $x = x'$ を与えるので、このマップは単射的です。
:::

::: lean prop:yon-down-sets
:::

@fig:yon-down-sets は、$12$ の約数を割りやすい順に示します (@ex:cat-divisors)。このポーズセットには$10$のダウンセットが付いています。そのうち 6 つは $\mathord{\downarrow} x$ という形式ですが、$\{1, 2, 3\}$ などの他の 4 つはそうではありません。

::: figure fig:yon-down-sets {fig=f6-yon-down-sets width=0.85}
左: $12$ の約数を割りやすい順に並べたもの。右: このポーズセットの $10$ ダウンセット。包含順に並べられ、各包含のエッジが 1 つの要素を追加します。アクセントカラーの 6 つのダウンセット $\mathord{\downarrow} x$ は、左側のポーズセットのコピーを形成します。プログラムはダウンセットをリストし、$10$ があることを確認し、$\mathord{\downarrow} x \subseteq \mathord{\downarrow} x'$ のときに $x$ が $x'$ を正確に除算することを確認します。
:::

## 質問

どちらの結果も、射によるオブジェクトを調べています。 1 つのオブジェクト $\ast$ を持つカテゴリ $\mathsf{B}G$ では、射は $G$ の要素であり、$\lambda_g$ は左側の $g$ との合成です。ポーズセット $P$ の範疇では、ちょうど $y \le x$ のときの射 $y \to x$ が存在するので、$\mathord{\downarrow} x$ は $x$ への射を持つオブジェクトの集合です。

一般カテゴリ $\mathcal{C}$ では、オブジェクト $X$ への射は、オブジェクト $Y$ ごとに 1 つずつ、集合 $\operatorname{Hom}(Y, X)$ になります。第 2 章までに、それらはホム関手 $\operatorname{Hom}(-, X) \colon \mathcal{C}^{\mathrm{op}} \to \mathsf{Set}$ (@def:fnt-hom-functors) を形成します。この章では 2 つの質問があります。

1. $G$ が $S_G$ に入り、$P$ がそのダウンセットに入るように、$X$ は、損失なく、$X \mapsto \operatorname{Hom}(-, X)$ によって関手 $\mathcal{C}^{\mathrm{op}} \to \mathsf{Set}$ のカテゴリに入りますか?
2. @thm:yon-cayley の証明では、正しい乗算で交換されるマップは、$1$ の値によって決定されます。このステップの一般的な形式は何ですか?

@sec:yon-lemma の米田補題は 2 番目の質問に答え、@sec:yon-embedding の米田埋め込みは最初の質問に答えます (「はい」)。

::: check chk:yon-cayley
1. 加算で書く$\mathbb{Z}/4$には、4つの要素の順列$\lambda_1$をサイクルとして書きます。
2. すべての左乗算と可換であるが、左乗算ではない $S_3$ の全単射を見つけます。
3. $12$ の約数で、$\mathord{\downarrow} 6$ をリストし、$\mathord{\downarrow} x$ の形式ではないダウンセットを見つけます。
:::
