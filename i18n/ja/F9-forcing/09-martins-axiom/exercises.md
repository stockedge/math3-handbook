---
title: 演習
---

これらの演習では、$M$ は ZFC の可算推移モデルです。 $2^{\aleph_0}$ を $\mathfrak{c}$ と書きます。

::: exercise exr:itma-smaller {level=1}
$\lambda < \kappa$ を無限基数とします。

1. $\mathrm{MA}(\kappa)$ が $\mathrm{MA}(\lambda)$ を暗黙的に示すのはなぜですか?
2. $\mathrm{MA}(\kappa)$ と仮定します。 $p$ を ccc ポーズセットの条件とし、$\mathcal{D}$ を最大 $\kappa$ 密集合の集合とする。 $p$ を含み、各 $D \in \mathcal{D}$ を満たすフィルターがあることを示します。
:::

::: exercise exr:itma-collapse {level=1}
すべてを満たすフィルターがないような、$\operatorname{Fn}(\omega, \omega_1)$ の密なサブセット $\aleph_1$ を見つけます。 @def:itma-ma のどの仮説が欠落していますか?
:::

::: exercise exr:itma-four {level=1}
どの 2 つのメンバーも 1 つの共通要素を持ち、3 つのメンバーが 1 つを持たない、4 組の自然数のほぼ素な族を見つけます。次に、メンバーのうち 2 つを有限に満たし、他の 2 つを無限に満たす集合を見つけます。
:::

::: exercise exr:itma-aleph-one {level=1}
$\mathrm{MA}$ および $\mathfrak{c} = \aleph_2$ と仮定します。 $X$ を $\aleph_1$ 実数のセットとし、$f: \mathbb{R} \to \mathbb{R}$ を任意の関数とします。 $f[X]$ のメジャーがゼロであり、メジャーであることを示します。
:::

::: exercise exr:itma-closed {level=2}
マーティンの公理の ccc を、各減少シーケンス $p_0 \ge p_1 \ge \dots$ が下限を持つという条件に置き換えることはできますか?

1. ZFC で表示: $\mathbb{P}$ にこのプロパティがあり、$\mathcal{D}$ が $\aleph_1$ 密集合のセットである場合、各 $D \in \mathcal{D}$ を満たすフィルターが存在します。
2. このプロパティを持つポセットと、そのようなフィルターが存在しない $\aleph_2$ 密セットを検索します。
:::

::: exercise exr:itma-boolean {level=2}
$\mathrm{MA}(\kappa)$ のステートメントがすべてのポーズセット $\mathbb{B} \setminus \{0\}$ に対して真であるとします。ここで、$\mathbb{B}$ は完全なブール代数です。 $\mathrm{MA}(\kappa)$を表示します。 (@lem:itma-smallと@thm:fpos-completionを使用してください。)
:::

::: exercise exr:itma-centered {level=2}
$\mathrm{MA}(\aleph_1)$ と仮定します。

1. $Y$ を ccc ポーズセットの不可算サブセットとする。 $Y$ には数えられないサブセット $Z$ があり、$Z$ の有限個の要素が共通の拡張子を持つことを示します。
2. $(\mathbb{P}_i)_{i \in I}$ を ccc ポーズセットのファミリーとする。 *有限サポート製品*は、有限集合 $s \subseteq I$ と $p(i) \in \mathbb{P}_i$ 上の関数 $p$ で構成されます。 $\operatorname{dom}(p) \subseteq \operatorname{dom}(p')$の場合は$p' \le p$、すべての$i \in \operatorname{dom}(p)$の場合は$p'(i) \le p(i)$とします。 ccc があることを示します。
:::

::: exercise exr:itma-dominate {level=2}
$\mathrm{MA}(\kappa)$ を想定し、$F \subseteq \omega^\omega$ には最大でも $\kappa$ 要素を含めます。条件が有限シーケンス $s$ と有限 $E \subseteq F$ を持つペア $(s, E)$ であるポセットを見つけ、それを使用してすべての $f \in F$ について $f \le^* g$ を持つ $g$ を取得します。セクション 9.8 は使用しないでください。
:::

::: exercise exr:itma-check-product {level=2}
$\mathbb{P}, \mathbb{Q} \in M$ をポーズセットとします。

1. $(p, q) \mapsto (p, \check{q})$ が $\mathbb{P} \times \mathbb{Q}$ から $\mathbb{P} * \check{\mathbb{Q}}$ への同型写像であることを示します。
2. $\dot{\mathbb{Q}}$ を $\mathbb{1} \Vdash \dot{\mathbb{Q}} = \check{\mathbb{Q}}$ と同じ順序の別の名前とし、すべての $\check{q}$ をそのドメイン内に置きます。マップが $\mathbb{P} * \dot{\mathbb{Q}}$ に密に埋め込まれていることを示します。一般的にオンにならないのはなぜですか?
:::

::: exercise exr:itma-limit-cohen {level=2}
$\mathbb{P}_\omega$ を、$\dot{\mathbb{Q}}_n$ と $n \in \omega$ の有限サポート反復とする。各 $\dot{\mathbb{Q}}_n$ に 2 つの互換性のない要素が強制法的に含まれるとします。 $\dot{a}_n, \dot{b}_n$ をそのような要素の名前とします。 $G$ を $\mathbb{P}_\omega$ では汎用とし、$\dot{a}_n$ の値が $H_n$ にある場合は $c(n) = 1$、それ以外の場合は $c(n) = 0$ とします。 $\{p \in \operatorname{Fn}(\omega, 2) : p \subseteq c\}$ が $M$ の汎用フィルターであることを示します。したがって、$M[G]$ には、$M$ に対するコーエン実数があります。
:::

::: exercise exr:itma-not-maximal {level=2}
1. $\omega$ 上の可算無限のほぼ素な族が最大ではないことを示します。さらに無限の集合を追加できます。
2. $\mathrm{MA}$ と仮定します。 $\omega$ 上の各無限最大値のほぼ素なファミリのサイズが $\mathfrak{c}$ であることを示します。
:::

::: exercise exr:itma-weak-power {level=2}
1. $\mathrm{MA}$ が $2^{<\mathfrak{c}} = \mathfrak{c}$ を意味することを示します。
2. @thm:itma-solovay-tennenbaum の $\kappa$ に関する両方の仮説が必要であることを示します。 $M$ の ccc 拡張が $\mathrm{MA}$ および $2^{\aleph_0} = \kappa$ を満たす場合、$\kappa$ は $M$ で正規であり、$M$ では $2^{<\kappa} = \kappa$ です。
:::

::: exercise exr:itma-luzin {level=3}
$\mathrm{MA}$ と仮定します。わずかな集合 $N$ ごとに $|X \cap N| < \mathfrak{c}$ となるような、$|X| = \mathfrak{c}$ を伴う集合 $X \subseteq \mathbb{R}$ が存在することを示します。 (数えられるほど多くの閉集合の和集合である $\mathfrak{c}$ の貧弱な集合があります。)
:::

::: exercise exr:itma-special {level=3}
$\mathrm{MA}(\aleph_1)$ を仮定し、$T$ をアロンザイン ツリーとします。 $T$ が特別であること、つまり数え切れないほど多くのアンチチェーンの結合であることを示します。 $\mathbb{S}$ を、$\supseteq$ で順序付けされた、$\operatorname{dom}(p)$ 内のすべての $s <_T t$ に対する $p(s) \ne p(t)$ を伴う $T$ から $\omega$ までの有限部分関数 $p$ のポセットとします。

1. $\mathbb{S}$ に ccc がある場合、$T$ が特別であることを示します。
2. $\mathbb{S}$ に ccc がないとします。すべての $\alpha < \beta$ に対して $x^\alpha_i <_T x^\beta_j$ を含む $i, j$ が存在するように、$n \ge 1$ と $\alpha < \omega_1$ のペアごとの素集合 $\{x^\alpha_1, \dots, x^\alpha_n\} \subseteq T$ を見つけます。
3. 可算補数を持つすべてのセットを含む $\omega_1$ 上の限外フィルター $U$ を考えてみましょう。いくつかの $i, j$ と数え切れないほど多くの $\alpha$ に対して $\{\beta : x^\alpha_i <_T x^\beta_j\} \in U$ があることを示してください。 $T$ で数えられないチェーンを見つけます。
:::

::: exercise exr:itma-random {level=3}
$M$ で GCH を true とします。まず $M$ で作業します。 $I = \omega_2 \times \omega$ とし、$\mu$ を $2^I$ 上の積メジャーとし、各座標は $0$ または $1$ で、確率は $\frac{1}{2}$ です。 $\mathbb{B}$ を、座標が生成する σ 代数における正の測度のセットのポセットとし、$\subseteq$ で順序付けします。

1. $\mathbb{B}$ に ccc があり、$|\mathbb{B}| = \aleph_2$ があることを示します。
2. $p \Vdash \dot{f} \in \omega^\omega$ にしましょう。すべての $n$ について、$q \Vdash \dot{f}(n) \le \check{g}(n)$ を使用して $q \le p$ および $g \in M$ を検索します。 ($n$ ごとに、有限個の可能な値を保持し、測定値はほとんど失われません。)
3. 拡張子に $\mathfrak{d} = \aleph_1$ と $\mathfrak{c} = \aleph_2$ を表示します。
:::

::: exercise exr:itma-tower {level=4 source=rothberger1948}
$\mathfrak{p} = \aleph_1$ が $\mathfrak{t} = \aleph_1$ を意味することを示します。 $\mathfrak{p} = \aleph_1 < \mathfrak{t}$ と仮定し、$\mathcal{F} = \{B_\alpha : \alpha < \omega_1\}$ が強い有限交差特性を持ち、擬似交差がないとします。

1. $\mathcal{F}$ が有限交差点の下で閉じていると仮定できるのはなぜですか?
2. $C_0 \supseteq C_1 \supseteq \dots$ を、$B \in \mathcal{F}$ を含むすべての $C_n \cap B$ が無限になるように設定します。 $\aleph_1 < \mathfrak{b}$ を使用して、$B \in \mathcal{F}$ を含むすべての $C \cap B$ が無限になるように、すべての $n$ に対して $C \subseteq^* C_n$ を含むセット $C$ を見つけます。
3. $\alpha < \beta$ および $A_{\alpha + 1} \subseteq B_\alpha$ の $A_\beta \subseteq^* A_\alpha$ を使用してシーケンス $(A_\alpha)_{\alpha < \omega_1}$ を構築します。矛盾を見つけてください。
4. $\mathfrak{p} = \aleph_2$ のどこで証明が失敗しますか?
:::

::: exercise exr:itma-wait {level=2 compute=true}
タスク $(\beta, \gamma)$ は、ステップ $\beta$ からその順番まで *待機*します。 $\beta, \gamma < 100$ でタスクを見てください。

1. @alg:itma-bookkeeping の最長待機時間と平均待機時間を計算します。側面 $n$ の公式を推測し、証明してください。
2. 対角線 $\beta + \gamma = 0, 1, 2, \dots$ に沿って、$(0, d)$ から $(d, 0)$ までの最長待ち時間を見つけます。
:::

::: exercise exr:itma-lean {level=2 lean=true}
シーケンス `x : ℕ → Bool` の @lem:itma-branches の主要部分をLeanで証明します。各分岐は無限であり、2 つの異なるシーケンスの分岐には有限の交差があります。 `x` のブランチは、リスト `(List.range n).map x` のセットです。
:::

## それについて話してください

- *友人に説明してください。* Martin の公理はなぜ ccc を要求し、なぜ $2^{\aleph_0}$ 未満の密集合を要求するのでしょうか?
- $\mathbf{V} = \mathbf{L}$ の下には Suslin ラインがありますが、MA の下には何もありません。 2 つの公理のうちの 1 つが真実に近いでしょうか?何が理由として考慮されますか?
- *教えてください。* 床に 5 つのレベルを持つ二分木を描きます。根元からコイントスで降りる二人。それらがどのくらいの時間一緒に留まるかをセクション 9.9 の数値と比較してください。
