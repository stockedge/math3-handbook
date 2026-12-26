---
title: ソリューション
---

## 自分自身を確認してください

::: answer chk:itma-opening
1. 3 点の周囲に長さ $\frac{1}{16}$ の 3 つの間隔を追加します (たとえば、$2$ の周囲に $(2 - \frac{1}{32}, 2 + \frac{1}{32})$)。全長は$\frac{3}{4} + \frac{3}{16} = \frac{15}{16} < 1$です。
2. $n \ge 1$、および $p_0 = \emptyset$ を $p_n = (0, 1 - 2^{-n})$ とします。下限には $(0, 1)$ 区間全体が含まれ、その全長は少なくとも $1$ になります。
3. 特定の $g$ では、関数 $g + 1$ はすべての場所で $g$ より大きくなります。
4. いや3回も。 CH では、$\aleph_1$ が連続体のサイズです。したがって、すべての実数の集合、1 点を持つすべての集合、およびすべての関数を取得できます。
:::

::: answer chk:itma-axiom
1. $g = \bigcup G$ が関数であると言うときに使用されます。 $G$ の 2 つの条件は共通の拡張子を持っているため、同じ場所に 2 つの値が与えられることはありません。
2. @prop:itma-bounds のパート 3 までには、少なくとも $\aleph_6$ です。
3. $\mathbb{Q}$ は $\mathbb{P}$ のサブセットであるため、密なセットが多くても可算です。可算 $\mathbb{P}$ の場合、$\mathbb{Q} = \mathbb{P}$ が取れるので、補題は何も新しいことを示しません。
4. はい。 $a$ を互換性のない条件の 1 つとします。それ自体以外に拡張子はありません。そのため、各密セットには $a$ が含まれます。フィルター $\{a, \mathbb{1}\}$ はそれらすべてを満たします。ポセットには ccc がないため、このようなフィルターには ccc は必要ありません。
:::

::: answer chk:itma-category-measure
1. 有理終点を持つ区間の無限リストは数え切れないほどあります。したがって、$\aleph_1$ 条件のうち 2 つが同じカバーを持たないことが起こります。
2. たとえば、$\{q\}$ と $q \in \mathbb{Q}$ のセットである場合、$N_\xi$ の和集合は密になる可能性があります。そうすれば、空でないオープン セットはすべてを見逃すことはありません。証明では、1 つの $U$ と $B_m \subseteq U$ を含む条件では、$B_m$ を満たす $N_\xi$ を見逃すことは保証できません。
3. 1 番目、3 番目、4 番目は真実です。 4 番目の場合、各開いた間隔には $2^{\aleph_0} > \kappa$ ポイントがあります。 2 番目の値は false になる可能性があります。$X$ には $\mathbb{Q}$ が含まれる可能性があります。
4. 次に、2 つの休符を合わせると $2 (\varepsilon - \ell)$ よりも短いことがわかるだけです。合計 $\ell + 2 (\varepsilon - \ell)$ は $\varepsilon$ より大きくなります。
:::

::: answer chk:itma-consequences
1. 最初のペアには互換性がありません。一般的な拡張子 $(s, F)$ には $4 \in s$ が含まれますが、$4 \in B_0$ は $\{1\}$ には含まれません。 2 番目のペアには互換性があり、$(\{1, 3\}, \{B_0\})$ は一般的な拡張子です。
2. 最初の違いは、$k = 3$ の場所です。したがって、$k + 1 = 4$ の共通要素として、$\emptyset$、$0$、$00$、$001$ があります。
3. $D_\alpha$が密である証拠に。通常ではないツリーでは、ノードはその上位レベルのノードを持つことができません。
4. いいえ。条件 $\{(0, \alpha)\}$ と $\alpha < \omega_1$ はペアとして互換性がありません。このポセットにはcccがありません。
:::

::: answer chk:itma-two-step
1. $(p, \check{a}_0)$のみ。条件 $p$ は、$a_1$ が 2 番目のポーズセットに含まれるかどうかを決定せず、$a_2$ が 2 番目のポーズセットに含まれないように強制法します。
2. いいえ。共通の拡張子 $(r, \dot{q})$ では、$\dot{q}$ が $a_0$ より下かつ $a_1$ よりも下になるように強制法されます。これら 2 つは異なるコンポーネント内にあり、両方の下に要素はありません。
3. @lem:itma-often では $\beta$ が得られ、ステップ「$K$ は $M[G]$ では数えられません」では、ccc が $\omega_1$ を保持するためです。
4. それ以外の場合、ペアは適切なクラスを形成します。 $M[G]$ のポーズセットの要素には、名前の適切なクラスがあります。
:::

::: answer chk:itma-iteration
1. $\operatorname{supp}(p) = \{0, 5\}$。制限 $p \restriction 5$ は値 $\check{s}$ を持ち、$0$ に $s = \{(3, 1)\}$ があり、最大の要素は $1, 2, 3, 4$ にあります。
2. $\beta < \alpha$と$R \subseteq \beta$の選択で。 $\alpha = \beta' + 1$ の場合、$\beta'$ は $R$ に含めることができます。
3. $\kappa = \omega$ の場合、可算多くの有限サポートの和集合 $S$ はすべて $\omega$ になる可能性があります。したがって、制限する必要はありません。長さ $\omega$ の @ex:itma-cohen-iteration では、$n$ 番目のエントリが $n$ 番目の Cohen 実数の最初のエントリである実数を取得します。型番$M[G_n]$にはありません。
4. 両方の関数は $\beta$ で一致します。 $\beta \le \gamma < \alpha$ の場合は $\gamma \notin \operatorname{supp}(p)$ があるため、$p(\gamma) = \dot{\mathbb{1}}_\gamma$ になります。これは、$\gamma$ における $i_{\beta\alpha}(p \restriction \beta)$ の値です。
:::

::: answer chk:itma-model
1. $M[G]$ の MA は、$M[G]$ のすべての ccc ポーズセットについて述べており、それらのほとんどは $M$ にはありません。また、$M$ の ccc ポセットは、Suslin ツリーのポセットのように、途中で ccc を失う可能性があります。
2. ターン $\alpha$ では、$M[G_\alpha]$ の ccc が必要です。この場合のみ、$\dot{\le}_\alpha$ の値は $R$ になります。 $M[G]$ の ccc から取得します。
3. 仮説 $2^{<\omega_1} = \omega_1$ は、$M$ の CH が真であると述べています。次に、定理は CH と MA による拡張を与えます。 CH は MA を意味するため、これは新しいことではありません。
4. いいえ、$\omega_\omega$ は正規ではありません。 @cor:itma-regular では、MA の下では他の方法でこの値を得ることができません。はい: $\kappa = \omega_{\omega + 1}^M$ は通常で、GCH による $M$ の $2^{<\kappa} = 2^{\aleph_\omega} = \kappa$ です。
:::

::: answer chk:itma-characteristics
1. $\{2^j : j \in \omega\}$のセットです。指定された $m$ の場合、$j < m$ を持つ要素 $2^j$ のみが $B_m$ の外にあります。
2. 2 つの連続する要素 $a < a'$ については、ギャップが大きいことがわかっています。 $n$ と $n$ の上の最初の要素 $a$ の間には、長さ $1$ のギャップが存在する可能性があります。したがって、$a$ は $f_\alpha(n)$ については何も示しませんが、次の要素は $f_\alpha(a) \ge f_\alpha(n)$ よりも大きくなります。
3. いいえ、$\mathfrak{b} \le 2^{\aleph_0}$ 以来です。 Cohen モデルでは $\mathfrak{b} = \aleph_1$ なので、$\mathfrak{p} = \mathfrak{t} = \aleph_1$ by @eq:itma-inequalities。
4. $\mathrm{MA}$のみ。 PFA と MM は $\mathrm{MA}(\aleph_1)$ を意味し、したがって $2^{\aleph_0} > \aleph_1$ を意味します。
:::

::: answer chk:itma-computing
1. $t = 30$ の場合、$m = 5$ と $j = 5$ があるため、タスクは $(5, 5)$ になります。タスク $(5, 2)$ はターン $25 + 10 - 2 = 33$ で処理されます。
2. はい。 $d = \beta + \gamma$ の場合、$(\beta, \gamma)$ の順番は $d (d + 1) / 2 + \beta \ge \beta$ になります。
3. $11 = 2 \cdot 5 + 1$、$5 = 2 \cdot 2 + 1$、$2 = 2 \cdot 0 + 2$。したがって、$11$ はノード $100$ です。これは、$1, 0, 0$ で始まる各ブランチにあります。ブランチがゼロで進む場合、その次のノードは $23$ になります。
:::

## 演習

::: solution exr:itma-smaller
1. 最大 $\lambda$ の密集合のセットには、最大 $\kappa$ の要素が含まれます。したがって、$\mathrm{MA}(\kappa)$ が提供するフィルターは $\mathrm{MA}(\lambda)$ に適しています。
2. 最大の条件を $p$ とする $\mathbb{Q} = \{q : q \le p\}$ とします。指定されたポーズセットで互換性のある $\mathbb{Q}$ の 2 つの要素には共通の拡張子があり、それは $\mathbb{Q}$ にあります。つまり、$\mathbb{Q}$ には ccc があります。 $D \in \mathcal{D}$ の場合、セット $D \cap \mathbb{Q}$ は $\mathbb{Q}$ に密集します。 $H$ を、これらすべてのセットを満たす $\mathbb{Q}$ のフィルターとします。 $H$ の一部の要素の上にあるすべての条件のセットがフィルターです。 $p$が含まれており、各$D$を満たします。
:::

::: solution exr:itma-collapse
$n \in \omega$ の場合、$E_n$ を $n$ で定義された条件のセットとします。 $\alpha < \omega_1$ の場合、$D_\alpha$ を、どこかの場所に値 $\alpha$ を持つ条件のセットとします。有限関数は自由な場所で任意の値によって拡張できるため、これらのセットは密です。そのうちの$\aleph_0 + \aleph_1 = \aleph_1$があります。

フィルタ $G$ がそれらをすべて満たす場合、$\bigcup G$ は $\omega$ から $\omega_1$ への関数になります。ただし、$\omega_1$ は数えられません。欠落している仮説は ccc です。条件 $\{(0, \alpha)\}$ と $\alpha < \omega_1$ は数えられないアンチチェーンを形成します。
:::

::: solution exr:itma-four
$\{1, 2, 3, 4\}$ の要素のペアは 6 つあります。数字 $0, 1, \dots, 5$ はペア $12, 13, 14, 23, 24, 34$ を表します。 $i = 1, 2, 3, 4$ の場合、$P_i$ を、$4$ で割った後の剰余 $i - 1$ を持つすべての $k \ge 6$ のセットとします。 $A_i$ が、$P_i$ と、そのペアに $i$ が含まれる 3 つの数字で構成されるものとします。それで
$$ A_1 \supseteq \{0, 1, 2\}, \quad A_2 \supseteq \{0, 3, 4\}, \quad A_3 \supseteq \{1, 3, 5\}, \quad A_4 \supseteq \{2, 4, 5\} . $$
セット $P_i$ はペアごとに素であるため、$A_i \cap A_j$ はペア $ij$ の数で構成されます。 $6$ より小さい数値はセットのうち 2 つのみに含まれるため、共通の要素を持つ 3 つのセットはありません。

$X = P_3 \cup P_4$ にしましょう。無限集合では $A_3$ と $A_4$ を満たし、空集合では $A_1$ と $A_2$ を満たします。
:::

::: solution exr:itma-aleph-one
セット $f[X]$ には最大でも $\aleph_1$ 要素があります。 1 つの点を含むセットはメジャー ゼロを持ち、どこにも密度がありません。 $\aleph_1 < \mathfrak{c}$ なので、$\mathrm{MA}(\aleph_1)$ になります。したがって、@thm:itma-null と @thm:itma-meager により、最大 $\aleph_1$ セット $\{y\}$ と $y \in f[X]$ の和集合はメジャー ゼロを持ち、わずかになります。関数 $f$ は、好きなだけワイルドにできます。
:::

::: solution exr:itma-closed
1. $\mathcal{D} = \{D_\alpha : \alpha < \omega_1\}$ にしましょう。再帰によって $\alpha < \omega_1$ に対して $p_\alpha$ を選択し、$\alpha < \beta$ に対して $p_\beta \le p_\alpha$ を選択します。 $p_0 = \mathbb{1}$にしましょう。 $p_{\alpha + 1} \le p_\alpha$ を $D_\alpha$ の要素とする。 $\alpha$ が限界である場合、それは可算であるため、最高値 $\alpha$ を持つ $\alpha_0 < \alpha_1 < \dots$ が存在します。 $p_\alpha$ をシーケンス $p_{\alpha_0} \ge p_{\alpha_1} \ge \dots$ の下限とします。次に、$p_\alpha$ は、$p_\beta$ と $\beta < \alpha$ の下にあります。セットの$G = \{q : p_\alpha \le q \text{ for some } \alpha < \omega_1\}$はフィルタで、$\alpha$ごとに$p_{\alpha + 1} \in D_\alpha$が入っています。
2. $\mathbb{P}$ を、$\omega_1$ から $\omega_2$ までのすべての可算部分関数の集合とし、$\supseteq$ で順序付けします。条件のシーケンス $p_0 \subseteq p_1 \subseteq \dots$ の和集合は条件であるため、$\mathbb{P}$ はプロパティを持ちます。 $\xi < \omega_1$ の場合、$\xi$ で定義された条件が密です。 $\alpha < \omega_2$ の場合、可算関数には $\omega_1$ に空き場所があるため、値 $\alpha$ を持つ条件は密です。これらの $\aleph_2$ セットをすべて満たすフィルターは、$\omega_1$ から $\omega_2$ への関数を提供します。そのような機能はありません。

したがって、この性質では、$\aleph_1$ 密集合の場合は ZFC の定理であり、$\aleph_2$ 密集合の場合は偽となります。この形式には新しい公理が入る余地はありません。
:::

::: solution exr:itma-boolean
@lem:itma-small によって、$|\mathbb{P}| \le \kappa$ を含む ccc ポーズセット $\mathbb{P}$ と、最大 $\kappa$ の密なサブセットのセット $\mathcal{D}$ を取得できます。 $\mathbb{B}$ を完全なブール代数とし、$e: \mathbb{P} \to \mathbb{B} \setminus \{0\}$ を @thm:fpos-completion の密な埋め込みとします。

*ccc.* $(b_\xi)$ を $\mathbb{B} \setminus \{0\}$ のアンチチェーンにします。 $p_\xi$ と $e(p_\xi) \le b_\xi$ を選択します。 $p_\xi$ と $p_\eta$ の共通拡張子 $r$ は、$e(r) \le b_\xi, b_\eta$ になります。したがって、$p_\xi$ はペアごとに互換性がなく、数えられるほどしかありません。

*密集合。* $D \in \mathcal{D}$ の場合、$D^*$ をすべての $b \ne 0$ の集合とし、一部の $p \in D$ については $b \le e(p)$ とします。 $b$ の場合、$q$ を $e(q) \le b$ で取得し、次に $p \le q$ を $D$ で取得します。したがって、$e(p) \in D^*$ は $b$ よりも下になります。 $p, p' \in \mathbb{P}$ の場合、$E_{p, p'}$ をすべての $b \ne 0$ のセットとします。

- $p$ および $p'$ の共通拡張子 $r$ の場合は、$b \wedge e(p) = 0$、$b \wedge e(p') = 0$、または $b \le e(r)$。

このセットは濃いですね。 $b$ が与えられた場合、$b' \le b$ が最初の 2 種類に属さないと仮定します。 $q$ を $e(q) \le b$ と組み合わせます。次に $e(q) \wedge e(p) \ne 0$、つまり $q$ と $p$ は共通の拡張子 $q_1$ を持ちます。同様に、$q_1$ と $p'$ には共通の拡張子 $r$ があります。次に、$e(r) \le e(q) \le b$ は 3 番目の種類です。

*フィルター* これらは最大でも $\kappa$ セットです。 $H$ をそれらすべてを満たす $\mathbb{B} \setminus \{0\}$ のフィルターとし、$G = \{p : e(p) \in H\}$ とします。上向きに閉じられています。 $b \in H \cap D^*$ の場合は、$p \in D$ の場合は $b \le e(p)$、つまり $p \in G \cap D$ になります。 $p, p' \in G$ にして、$b \in H \cap E_{p, p'}$ にしてみましょう。 $H$はフィルターなので、$b$は$e(p)$および$e(p')$と互換性があります。したがって、$p$ と $p'$ の共通拡張子 $r$ の $b \le e(r)$、および $r \in G$。したがって、$G$ は、それぞれの $D \in \mathcal{D}$ を満たすフィルターです。
:::

::: solution exr:itma-centered
1. $\alpha < \omega_1$ にはペアごとに異なる $p_\alpha \in Y$ を選択します。 @lem:itma-knaster には、フィルター $G$ と、すべての $\alpha \in K$ に対する $p_\alpha \in G$ を含む数えられない $K \subseteq \omega_1$ があります。 $Z = \{p_\alpha : \alpha \in K\}$にしましょう。フィルタの有限の多くの要素には共通の拡張子があります。
2. @thm:itma-product と帰納法により、有限個の ccc ポーズセットの積は ccc を持ちます。 $(p_\xi)_{\xi < \omega_1}$ を有限サポート積の条件群とする。 @lem:cnch-delta-system によって、$J$ 内のすべての $\xi \ne \eta$ に対して $\operatorname{dom}(p_\xi) \cap \operatorname{dom}(p_\eta) = R$ となるような、無数の $J \subseteq \omega_1$ と有限の $R$ が存在します。関数 $p_\xi \restriction R$ は、$\mathbb{P}_i$ と $i \in R$ の有限積の要素です。したがって、$J$ には $\xi \ne \eta$ があり、$p_\xi \restriction R$ と $p_\eta \restriction R$ には共通の拡張子 $r$ が付いています。 $q$ を、$R$ の $r$、$\operatorname{dom}(p_\xi) \setminus R$ の $p_\xi$、および $\operatorname{dom}(p_\eta) \setminus R$ の $p_\eta$ である関数とします。 $p_\xi$と$p_\eta$の共通拡張子です。
:::

::: solution exr:itma-dominate
すべての $f \in E$ とすべての $n \in \operatorname{dom}(s') \setminus \operatorname{dom}(s)$ について、$s \subseteq s'$、$E \subseteq E'$、および $s'(n) \ge f(n)$ の場合は $(s', E') \le (s, E)$ とします。セット $E$ は約束です。これ以降、シーケンスは $E$ の関数の上に留まります。

*ccc.* $(s, E \cup E')$ は $(s, E)$ と $(s, E')$ を拡張し、可算数の有限シーケンス $s$ のみが存在します。

*密なセット。* $f \in F$ の場合、$f \in E$ との条件のセットは密です。 $n \in \omega$ の場合、$n \in \operatorname{dom}(s)$ の条件セットは密です。場所を次々に追加し、新しい場所 $k$ で最大の $f(k)$ を $f \in E$ で書き込み、$E = \emptyset$ の場合は $0$ を書き込みます。

$G$ をこれらの最大 $\kappa$ セットを満たすフィルターとする。 $G$ の条件のシーケンス $s$ は互いに適合し、それらの和集合は関数 $g: \omega \to \omega$ になります。 $f \in F$ とし、$(s, E) \in G$ を $f \in E$ とします。 $n \notin \operatorname{dom}(s)$にしましょう。 $(s', E') \in G$ と $n \in \operatorname{dom}(s')$、および 2 つの共通の拡張子 $(s'', E'')$ を考えてみましょう。次に$g(n) = s''(n) \ge f(n)$。ということで$f \le^* g$。
:::

::: solution exr:itma-check-product
1. チェック名は $\check{\mathbb{Q}} = \{(\check{q}, \mathbb{1}) : q \in \mathbb{Q}\}$ なので、そのドメインは $\{\check{q} : q \in \mathbb{Q}\}$ で、すべての $p$ は $\check{q} \in \check{\mathbb{Q}}$ を強制法します。それで地図はオンになりました。 $\check{q}$ の値は $q$ であるため、これは 1 対 1 です。注文名は$\mathbb{Q}$の注文の小切手名です。したがって、$q' \le q$ の場合に限り、$p' \Vdash \check{q}' \le \check{q}$ になります。したがって、$p' \le p$ および $q' \le q$ の場合に限り、$(p', \check{q}') \le (p, \check{q})$ となります。
2. パート 1 と同様に、マップは両方向の順序を維持します。 $(r, \dot{q})$ を $\mathbb{P} * \dot{\mathbb{Q}}$ の任意の条件とします。次に$r \Vdash \dot{q} \in \check{\mathbb{Q}}$。 @lem:fnam-decide には、$r' \le r$ と $q \in \mathbb{Q}$ と $r' \Vdash \dot{q} = \check{q}$ があります。つまり$(r', \check{q}) \le (r, \dot{q})$。これは画像が濃いことを示しています。また、マップが非互換性を維持していることも示しています。$(r, \dot{q})$ が $(p_1, q_1)$ および $(p_2, q_2)$ のイメージを拡張する場合、$(r', q)$ は $(p_1, q_1)$ および $(p_2, q_2)$ を拡張します。

$\dot{\mathbb{Q}}$ のドメインに値が決まっていない名前が含まれている場合、マップはオンになりません。たとえば、汎用実数が $0$ で始まる場合は $\mathbb{P} = \operatorname{Fn}(\omega, 2)$、$\dot{q}$ は値 $q_0$ を持つ名前とし、$1$ で始まる場合は $q_1$ とします。すると$(\mathbb{1}, \dot{q})$は画像に写っていません。
:::

::: solution exr:itma-limit-cohen
2 つの関数 $p, p' \subseteq c$ には共通の拡張子 $p \cup p'$ があるため、セットはフィルターになります。 $D \in M$ を $\operatorname{Fn}(\omega, 2)$ で密にします。 $c$ が $D$ の要素を拡張することを示します。

$p \in \mathbb{P}_\omega$ にしましょう。これを強制法する $q \le p$ を探します。 $n$ を $\operatorname{supp}(p) \subseteq n$ ほど大きくするとします。 $c(j)$ は $G_{j + 1}$ に依存するため、有限シーケンス $c \restriction n$ は $M[G_n]$ 内にあります。したがって、$\mathbb{P}_n$ には $r \le p \restriction n$ があり、$r$ によって $s$ が $c$ の先頭になるように強制法される $s \in 2^n$ があります。 $t_0 \in D$ を $t_0 \supseteq s$ で取得し、それを $m \ge n$ で有限シーケンス $t \in 2^m$ に拡張します。

今度は$r_n = r$から続けます。 $n \le j < m$ とし、$r_j \in \mathbb{P}_j$ が与えられたとします。 @lem:itma-names には、$r_j' \le r_j$ と $\dot{q}_j \in \operatorname{dom}(\dot{\mathbb{Q}}_j)$ があり、$r_j'$ は、$t(j) = 1$ の場合は $\dot{q}_j = \dot{a}_j$ を強制法し、$t(j) = 0$ の場合は $\dot{q}_j = \dot{b}_j$ を強制法します。 $r_{j + 1}$ を $r_j'$ とし、さらに値 $\dot{q}_j$ を $j$ にします。最後のステップの後は、$q = i_{m\omega}(r_m)$ にします。 $\operatorname{supp}(p) \subseteq n$と$q \restriction n \le p \restriction n$なので、$q \le p$があります。

$q \in G$ にしましょう。続いて$c \restriction n = s$。 $n \le j < m$にしましょう。 $t(j) = 1$ の場合、$\dot{a}_j$ の値は $H_j$ にあるため、$c(j) = 1$ になります。 $t(j) = 0$ の場合、$\dot{b}_j$ の値は $H_j$ にあります。 $\dot{a}_j$ の値は互換性がないため、$H_j$、$c(j) = 0$ にはありません。ということで$c \supseteq t \supseteq t_0 \in D$。

したがって、「$c$ が $D$ の要素を拡張する」ことを強制法する条件 $q$ は密であり、$G$ にはそれらの 1 つが含まれます。
:::

::: solution exr:itma-not-maximal
1. 繰り返しはせずに、$A_0, A_1, \dots$ をメンバーとします。 $i < n$ に対して $A_n \cap A_i$ は有限であるため、集合 $A_n \setminus (A_0 \cup \dots \cup A_{n - 1})$ は無限です。したがって、このセットでは $k_0 < k_1 < \dots$ と $k_n$ を選択できます。 $X = \{k_n : n \in \omega\}$にしましょう。 $n > i$の場合は$k_n \notin A_i$。したがって、$X \cap A_i$ は各 $i$ に対して有限です。したがって、$X$ は新しいメンバーです。
2. $\mathcal{A}$ を、$|\mathcal{A}| < \mathfrak{c}$ とほぼ素な無限のファミリとする。 $\mathcal{F}$ を $\omega \setminus A$ と $A \in \mathcal{A}$ のセットのファミリーとします。強い有限交差の性質を持っています。 $A_1, \dots, A_n \in \mathcal{A}$の場合。さらにメンバー $A$ があり、$A \setminus (A_1 \cup \dots \cup A_n)$ は無限です。 @prop:itma-ma-characteristics $|\mathcal{F}| < \mathfrak{p}$ により、$\mathcal{F}$ には疑似交差 $X$ が存在します。 $A \in \mathcal{A}$ごとに、それは無限であり、$X \cap A$は有限です。したがって、$\mathcal{A}$ は最大ではありません。 $\omega$ 上のほぼ独立したファミリーには最大でも $\mathfrak{c}$ メンバーが含まれるため、最大のファミリーには正確に $\mathfrak{c}$ が含まれます。
:::

::: solution exr:itma-weak-power
1. $2^{<\mathfrak{c}}$ は、$2^\lambda$ と $\lambda < \mathfrak{c}$ の上位です。無限 $\lambda$ の場合、この電力は @cor:itma-regular による $\mathfrak{c}$ であり、有限 $\lambda$ の場合、それは有限です。
2. 拡張子を$M[G]$とします。 $M$ と同じ基数を持ちます。 By @cor:itma-regular $\kappa = 2^{\aleph_0}$は$M[G]$のレギュラーです。 $M$ に、より小さい順序数から $\kappa$ までの無制限の範囲の関数がある場合、それは $M[G]$ になります。つまり、$\kappa$ は $M$ の正規です。

$\lambda < \kappa$ を無限基数とします。 $M$ の $2^\lambda > \kappa$ を仮定し、$\nu$ を $\kappa$ の後の基数とします。次に、$M$ には $\nu$ から $\mathcal{P}(\lambda)$ への 1 対 1 関数があり、それは $M[G]$ にあります。パート 1 によると、$\mathcal{P}(\lambda)$ は $M[G]$ のサイズ $\kappa$ になります。つまり、$\nu$ は $M[G]$ の枢機卿ではなく、矛盾しています。したがって、各 $\lambda < \kappa$ および $2^{<\kappa} \le \kappa$ の $M$ 内の $2^\lambda \le \kappa$。他の方向は、各 $\lambda < \kappa$ の $2^\lambda > \lambda$ であるため、カントールの定理によって成立します。
:::

::: hint exr:itma-luzin
特別な形式のわずかなセットを $N_\xi$ と $\xi < \mathfrak{c}$ としてリストします。 $N_\eta$ と $\eta \le \xi$ のすべてのセット以外の $x_\xi$ を選択してください。まだポイントが残っているのはなぜですか?
:::

::: solution exr:itma-luzin
どこにも密でないセットには、どこにも密でないクロージャがあります。したがって、それぞれの貧弱な集合は、数えられるほど多くの閉集合の和集合である貧弱な集合に含まれます。 $(N_\xi)_{\xi < \mathfrak{c}}$ をこの形式のすべての貧弱なセットのリストとする。帰納的に選択する
$$ x_\xi \notin \bigcup_{\eta \le \xi} N_\eta \cup \{x_\eta : \eta < \xi\} . $$
これは可能です。右側のセットは、$\mathfrak{c}$ 未満のわずかなセットの結合であるため、@thm:itma-meager だけ貧弱になります。 @thm:baire-category といっても、$\mathbb{R}$ のすべてではありません。

$X = \{x_\xi : \xi < \mathfrak{c}\}$ にしましょう。 $x_\xi$ はペアごとに異なるため、$|X| = \mathfrak{c}$ になります。 $N$ をわずかにしましょう。次に、$\eta$ の場合は $N \subseteq N_\eta$、$\xi \ge \eta$ の場合は $x_\xi \notin N_\eta$ になります。したがって、$X \cap N \subseteq \{x_\xi : \xi < \eta\}$ となり、このセットの要素は $\mathfrak{c}$ よりも少なくなります。
:::

::: hint exr:itma-special
パート 2 では、ドメインに Δ システムの補題を使用し、条件が根で一致し、根の外側でも同じになるまで間引きます。パート 3 では、同じノードの下にある 2 つのノードが比較できることに注意してください。
:::

::: solution exr:itma-special
1. $t \in T$ の場合、$D_t$ を $p \in \mathbb{S}$ と $t \in \operatorname{dom}(p)$ のセットとします。 $p$ が使用しない値を $t$ に与えることができるため、これは密です。 $\aleph_1$ ノードがあります。したがって、$\mathbb{S}$ に ccc がある場合、$\mathrm{MA}(\aleph_1)$ は各 $D_t$ を満たすフィルター $G$ を与えます。すると、$f = \bigcup G$は$T$から$\omega$への関数になります。 $s <_T t$ の場合、$G$ の 2 つの条件の共通拡張が $s$ と $t$ で定義されるため、$f(s) \ne f(t)$ になります。したがって、各セット $\{t : f(t) = n\}$ はアンチチェーンであり、$T$ はこれらのセットの和集合です。
2. $(p_\alpha)_{\alpha < \omega_1}$ をペアごとに互換性のない条件とします。 @lem:cnch-delta-system によって、ドメインがルート $R$ を持つ Δ システムを形成するように、ファミリーを間引くことができます。 $R$ から $\omega$ まで数え切れないほど多くの関数があるため、すべての $p_\alpha$ が $R$ に同意すると仮定することもできます。すべてのセット $\operatorname{dom}(p_\alpha) \setminus R$ のサイズは同じ $n$ であると仮定できます。 $\{x^\alpha_1, \dots, x^\alpha_n\}$ と書きます。これらはペアごとに素です。 $p_\alpha$は異なるため、$n \ge 1$があります。

$T$ の各レベルは数えられます。したがって、各 $\gamma < \omega_1$ について、これらのセットの可算数だけが高さ $\gamma$ のノードを持ちます。したがって、$\alpha < \beta$ のすべてのノード $x^\beta_j$ がすべてのノード $x^\alpha_i$ よりも高くなるように、もう一度間引くことができます。残りの条件に再度 $\omega_1$ で番号を付けます。

$\alpha < \beta$ にしましょう。関数 $p_\alpha \cup p_\beta$ は条件ではありません。したがって、2 つのノード $s <_T t$ で同じ値になります。これらのノードは、両方が $\operatorname{dom}(p_\alpha)$ にあるわけではなく、両方が $\operatorname{dom}(p_\beta)$ にあるわけでもありません。つまり、1 つは $x^\alpha_i$ で、もう 1 つは $x^\beta_j$ です。高さがあるので$x^\alpha_i <_T x^\beta_j$。
3. $\alpha < \omega_1$ にしましょう。セット $\{\beta : \beta > \alpha\}$ は $U$ 内にあります。パート 2 では、$n^2$ セット $\{\beta > \alpha : x^\alpha_i <_T x^\beta_j\}$ の結合になります。したがって、そのうちの 1 つは $U$ にあり、$\alpha$ に依存するいくつかのペア $(i, j)$ になります。ペアは有限の数しかありません。したがって、すべての $\alpha \in K$ に対して $\{\beta : x^\alpha_i <_T x^\beta_j\} \in U$ など、固定の $i, j$ と数えられない $K \subseteq \omega_1$ があります。

$\alpha, \alpha' \in K$ にしましょう。 $\alpha$ と $\alpha'$ の 2 つのセットは $U$ にあるため、共通の要素 $\beta$ があります。次に、$x^\alpha_i$ と $x^{\alpha'}_i$ は両方とも $x^\beta_j$ を下回っているため、比較可能です。したがって、$\{x^\alpha_i : \alpha \in K\}$ はチェーンです。これらのノードはペアごとに異なるため、数えることはできません。しかし、$T$ はアロンザイン ツリーであり、数えられないチェーンはありません。つまり、$\mathbb{S}$ には ccc があり、$T$ はパート 1 によって特別です。
:::

::: hint exr:itma-random
2 つの条件は、それらの交差部分がメジャー 0 である場合にのみ互換性がありません。パート 2 では、$\dot{f}(n)$ を決定する $p$ 以下の条件の最大アンチチェーンを取得します。それは可算であり、そのメンバーの有限の多くが $p$ のほぼ全体の尺度を持っています。
:::

::: solution exr:itma-random
1. 2 つの条件は、それらの交差部分がメジャー 0 である場合にのみ互換性がありません。数えられないアンチチェーンがあった場合、一部の $n$ については、そのメンバーの $n$ よりも多くのメジャーが $\frac{1}{n}$ より大きくなります。ペアの交差部分のメジャーは 0 なので、和集合のメジャーは $1$ より大きくなります。これは誤りです。

$\aleph_2$ 生成器を備えた σ 代数は最大でも $\aleph_2^{\aleph_0}$ 要素を持ち、これは GCH による $\aleph_2$ です。 $\aleph_2$セット、$\{x : x(i) = 1\}$、$i \in I$は条件が異なります。つまり$|\mathbb{B}| = \aleph_2$。
2. 私たちは$M$で働いています。 $n \in \omega$にしましょう。 $\dot{f}(n)$ を決定する条件 $q \le p$ は、$p$ 以下に密です。 $A_n$ をそのような条件の最大アンチチェーンとする。それは数えられるほどです。メジャー ゼロのセットまでの和集合は $p$ です。それ以外の場合は、残りが条件となり、その下の決定条件が $A_n$ に追加される可能性があります。したがって、和集合 $u_n \subseteq p$ が $\mu(p \setminus u_n) \le 2^{-n - 2} \mu(p)$ を満たす有限集合 $A_n' \subseteq A_n$ が存在します。 $g(n)$ を、$A_n'$ のメンバーが $\dot{f}(n)$ に強制法する値の最大値とします。 $q = \bigcap_n u_n$にしましょう。それから
$$ \mu(p \setminus q) \le \sum_n 2^{-n - 2} \mu(p) = \tfrac{1}{2} \mu(p) , $$
したがって、$q$ が条件です。 $r \le q$ と $n \in \omega$ とします。 $r \subseteq u_n$ 以降、一部の $a \in A_n'$ では、セット $r \cap a$ がプラスの値になります。 $r$ 以下の条件であり、$\dot{f}(n) \le g(n)$ を強制法します。したがって、$\dot{f}(n) \le \check{g}(n)$ を強制法する条件は $q$ 以下に密であり、$q$ はそれを強制法します。
3. パート 1 では、拡張 $M[G]$ は $M$ と同じ基数を持ちます。パート 2 は各条件 $p$ に対して成立するため、この種の条件 $q$ は密です。したがって、$M[G]$ の各 $f \in \omega^\omega$ には、すべての $n$ に対して $f(n) \le g(n)$ を含む $g \in M$ が存在します。 $M$ の CH によって、$M$ には $\aleph_1$ 関数が存在するため、これらはサイズ $\aleph_1$ の支配的なセットを形成します。 @thm:itma-inequalities、$\mathfrak{d} = \aleph_1$付き。

$\alpha < \omega_2$ の場合、条件 $\{x : x(\alpha, n) = 1\}$ が $G$ にある場合にのみ、$x_\alpha(n) = 1$ を実行します。 $\alpha \ne \beta$にしましょう。すべての $x \in 2^I$ とすべての $n$ の $x(\alpha, n) = x(\beta, n)$ のセットにはメジャー ゼロがあります。したがって、各条件 $p$ に対して、$p$ の $x(\alpha, n) \ne x(\beta, n)$ が正の尺度を持つような $n$ があります。この部分は $x_\alpha \ne x_\beta$ を強制法します。したがって、$M[G]$ の $\mathfrak{c} \ge \aleph_2$ となります。 ccc によると、$\omega$ のサブセットに対する適切な名前は最大でも $\aleph_2^{\aleph_0} = \aleph_2$ です。ということで$\mathfrak{c} = \aleph_2$。
:::

::: hint exr:itma-tower
パート 2 では、$f_B(n)$ を $C_n \cap B$ の最小要素 (少なくとも $n$) とし、すべての $f_B$ を境界付ける $g$ を取得します。パート 3 では、$A_\alpha \cap B$ が各 $B \in \mathcal{F}$ に対して無限であるという帰納法仮説を維持します。
:::

::: solution exr:itma-tower
1. 有限個のメンバーのすべての交差を追加します。新しいファミリは再びサイズ $\aleph_1$ を持ち、強い有限交差特性を持ちます。その疑似交差は、$\mathcal{F}$ の 1 つになります。
2. $B \in \mathcal{F}$ および $n \in \omega$ の場合、$f_B(n)$ を $C_n \cap B$ の最小の $k \ge n$ とします。 @thm:itma-inequalitiesの$|\mathcal{F}| = \aleph_1 < \mathfrak{t} \le \mathfrak{b}$があります。したがって、すべての $B \in \mathcal{F}$ に対して $f_B \le^* g$ を含む $g$ が存在します。しましょう
$$ C = \bigcup_{n \in \omega} \{k \in C_n : n \le k \le g(n)\} . $$
$m \in \omega$ にしましょう。 $k \in C \setminus C_m$ の場合、$n \ge m$ の $C_n \subseteq C_m$ であるため、$k$ は $n < m$ とのセットから得られます。これらは有限個の有限集合であるため、$C \subseteq^* C_m$ となります。 $B \in \mathcal{F}$にしましょう。ほぼすべての $n$ には $n \le f_B(n) \le g(n)$ があるため、$f_B(n) \in C \cap B$ になります。 $f_B(n) \ge n$ なので、セット $C \cap B$ は無限大です。
3. 再帰によってシーケンスを構築し、$A_\alpha \cap B$ が各 $B \in \mathcal{F}$ に対して無限であるという仮説を保持します。 $A_0 = \omega$ と $A_{\alpha + 1} = A_\alpha \cap B_\alpha$ にしましょう。すると、$B_\alpha \cap B \in \mathcal{F}$なので、$A_{\alpha + 1} \cap B = A_\alpha \cap (B_\alpha \cap B)$は無限になります。 $\alpha < \omega_1$を極限とし、$\alpha_0 < \alpha_1 < \dots$を最高値$\alpha$とする。 $C_n = A_{\alpha_0} \cap \dots \cap A_{\alpha_n}$にしましょう。このセットは、有限セットのみが $A_{\alpha_n}$ と異なるため、$C_n \cap B$ は各 $B \in \mathcal{F}$ に対して無限になります。 $A_\alpha$ をパート 2 のセット $C$ とします。$\beta < \alpha$ には、$\beta < \alpha_n$ を含む $n$ があるため、$A_\alpha \subseteq^* C_n \subseteq A_{\alpha_n} \subseteq^* A_\beta$ になります。

$\omega_1 < \mathfrak{t}$ なので、シーケンス $(A_\alpha)_{\alpha < \omega_1}$ はタワーではありません。したがって、疑似交差 $A$ があります。それぞれの $\alpha$ には $A \subseteq^* A_{\alpha + 1} \subseteq B_\alpha$ があります。つまり、$A$ は $\mathcal{F}$ の擬似交差であり、矛盾しています。したがって、$\mathfrak{t} \le \aleph_1$、および $\mathfrak{t} = \aleph_1$ by @thm:itma-inequalities。
4. $\mathfrak{p} = \aleph_2$ の場合、シーケンスの長さは $\omega_2$ でなければなりません。次に、共ファイナリティ $\omega_1$ の制限 $\alpha$ があります。これらの場合、長さ $\omega_1$ が減少するシーケンスのパート 2 が必要です。パート 2 の証明では、$C_n$ ごとに 1 つずつ、数え切れないほど多くの有限の部分から $C$ を組み合わせていますが、これは数え切れないほど多くのセットでは機能しません。マリアリスとシェラの定理には他の方法が必要です。
:::

::: solution exr:itma-wait
1. @eq:itma-turn により、タスク $(\beta, \gamma)$ は、$\beta \le \gamma$ の場合は $\gamma^2$ ステップ待機し、$\beta > \gamma$ の場合は $\beta^2 + \beta - \gamma$ ステップ待機します。サイド $n$ の場合、最初の番号は最大でも $(n - 1)^2$ です。 2 番目は $\beta = n - 1$ と $\gamma = 0$ で最大です。したがって、タスク $(n - 1, 0)$ の最長待機時間は $(n - 1)^2 + (n - 1) = n (n - 1)$ です。

最初の $n^2$ ターンは、$\beta, \gamma < n$ のタスクを正確に扱います。平均回転数は $\frac{1}{2} (n^2 - 1)$、$\beta$ の平均は $\frac{1}{2} (n - 1)$ です。したがって、平均待ち時間は次のようになります。
$$ \tfrac{1}{2} (n^2 - 1) - \tfrac{1}{2} (n - 1) = \tfrac{1}{2} n (n - 1) , $$
最長待ち時間の半分。 $n = 100$ の場合、2 つの番号は $9900$ と $4950$ です。 `examples/F9/martin` の関数 `LongestWait` は、タスク $(99, 0)$ に $9900$ を与えます。
2. $d = \beta + \gamma$ にしましょう。 $d$ の対角線の前に $1 + 2 + \dots + d$ タスクがあります。したがって、ターンは $\frac{1}{2} d (d + 1) + \beta$、待機は $\frac{1}{2} d (d + 1)$ です。 $(99, 99)$ では最大ですが、$d = 198$ です。これにより、$99 \cdot 199 = 19701$ ステップが得られます。
:::

::: solution exr:itma-lean
```lean
import Mathlib.Data.Set.Finite.Range
import Mathlib.Data.Set.Finite.Lattice
import Mathlib.Data.List.Basic
import Mathlib.Order.Interval.Finset.Nat

/-- The branch of `x` in the binary tree: the set of its finite beginnings. -/
def branch (x : ℕ → Bool) : Set (List Bool) :=
  Set.range fun n => (List.range n).map x

theorem branch_infinite (x : ℕ → Bool) : (branch x).Infinite := by
  refine Set.infinite_range_of_injective fun m n h => ?_
  simpa using congrArg List.length h

theorem branch_inter_finite {x y : ℕ → Bool} (h : x ≠ y) :
    (branch x ∩ branch y).Finite := by
  obtain ⟨k, hk⟩ := Function.ne_iff.mp h
  refine ((Set.finite_Iic k).image fun n => (List.range n).map x).subset ?_
  rintro _ ⟨⟨n, rfl⟩, ⟨m, hm⟩⟩
  have hmn : m = n := by simpa using congrArg List.length hm
  subst hmn
  refine ⟨m, ?_, rfl⟩
  by_contra hn
  have hkm : k < m := not_le.mp hn
  exact hk ((List.map_inj_left.mp hm k (List.mem_range.mpr hkm)).symm)
```

セット `branch x` は、@lem:itma-branches のセット $A_x$ です。最初の定理は、それが無限であることを示しています。つまり、異なる長さのリストは異なります。 2 つ目では、$k$ を $x$ と $y$ が異なる場所にします。両方のブランチのリストの長さは $m$ です。 $k < m$ の場合、2 つのリストは $k$ の位置で異なります。つまり、$m \le k$ ですが、そのようなリストは有限の数しかありません。
:::
