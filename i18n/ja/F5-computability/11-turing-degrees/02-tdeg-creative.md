---
title: 創造的で生産的なセット
---

$\overline{K}$ は c.e. ではなく、証拠はさらに多くのことを示しています。各 c.e. $W_e$ を $\overline{K}$ 内に設定すると、番号 $e$ は、$W_e$ が欠落している $\overline{K}$ のメンバーになります。 C.E.と呼ばれるポスト。このプロパティがクリエイティブ [@post1944] である補数のセット。

::: definition def:tdeg-creative (生産的で創造的なセット)
すべての $e$ に対して次のような計算可能な合計 $p$ がある場合、セット $Y \subseteq \mathbb{N}$ は **生産的** です。
$$ W_e \subseteq Y \implies p(e) \in Y \setminus W_e . $$
このような $p$ は、$Y$ にとって *生産的な機能* です。 A.E. $\overline{C}$ が生産的である場合、set $C$ は **クリエイティブ** です。
:::

::: lean def:tdeg-creative
:::

生産セット $Y$ は c.e. ではありません。つまり、$Y = W_e$ の場合は、$p(e) \in Y \setminus W_e = \emptyset$ になります。したがって、クリエイティブ セットは決定できません (@thm:cenum-complement)。 @fig:tdeg-productive が定義を描画します。

::: figure fig:tdeg-productive {fig=f5-tdeg-productive width=0.8}
$\mathbb{N}$ 内の生産的なセット $Y$。各 c.e. $W_e \subseteq Y$ を設定すると、生産関数は $W_e$ の外の $Y$ に数値 $p(e)$ を与えます。 $Y = \overline{K}$ の場合は、$p(e) = e$ を使用できます。
:::

::: proposition prop:tdeg-k-creative ($K$ はクリエイティブです)
1. $K$ はクリエイティブで、$\overline{K}$ の生産機能 $p(e) = e$ を備えています。
2. $Y$ が生産的で、$Y \le_m Z$ の場合、$Z$ は生産的です。したがって、$C$ がクリエイティブである場合、$D$ は c.e. です。と $C \le_m D$ の場合、$D$ はクリエイティブです。
:::

::: proof
1. $K$ は c.e.です。 by @prop:cenum-k-ce。 $W_e \subseteq \overline{K}$にしましょう。 $e \in W_e$ の場合、$\varphi_e(e)$ が定義されるため、$e \in K$ となり、$W_e \subseteq \overline{K}$ と矛盾します。したがって、$e \notin W_e$、および $e \notin K$ は同じ等価 $e \in W_e \iff e \in K$ になります。
2. $f$ が $Y$ を $Z$ に削減し、$p$ が $Y$ に対して生産的になるようにします。 s-m-n 定理 (@thm:halt-smn) により、$x$ 上の $P_{g(e)}$ が $f(x)$ 上で $P_e$ を実行するような、計算可能な合計 $g$ が存在します。次に$W_{g(e)} = f^{-1}(W_e)$。 $W_e \subseteq Z$にしましょう。次に $W_{g(e)} \subseteq f^{-1}(Z) = Y$ なので、$z = p(g(e))$ は $Y \setminus W_{g(e)}$ の中にあります。したがって、$z \notin f^{-1}(W_e)$ 以降は $f(z) \in Z$、および $f(z) \notin W_e$ になります。したがって、$f \circ p \circ g$ は $Z$ にとって生産的です。 2 番目のクレームは、@prop:rice-transitive による $\overline{C} \le_m \overline{D}$ です。
:::

::: lean prop:tdeg-k-creative
:::

それで、毎秒。 $K_0$ など、$K \le_m D$ を使用した $D$ の設定はクリエイティブです。次の結果では、ロジック内のクリエイティブ セットが見つかります。

::: proposition prop:tdeg-theory-creative (Theorems form a creative set) {lean="none: Mathlib has no proof system for first order logic"}
$T \supseteq \mathsf{Q}$ を $\mathcal{L}_A$ の c.e. で一貫した理論とする。公理のセット。そうすると、$T$ の定理のコードの集合 $\mathrm{Thm}_T$ が創造的になります。
:::

::: proof
$\mathrm{Thm}_T$ は c.e.です。 by @thm:cenum-theories。 $A = \{ d : \varphi_d(d) = 0 \}$ と $B = \{ d : \varphi_d(d) = 1 \}$ にしましょう。彼らはC.Eです。素であるため、@prop:ginc-rosser は、$d \in A$ の場合は $\mathsf{Q} \vdash \alpha(\bar{d})$、$d \in B$ の場合は $\mathsf{Q} \vdash \neg \alpha(\bar{d})$ を使用した式 $\alpha(x)$ を与えます。プログラム $P_{f(z, e)}$ に、任意の入力で $W_e$ と $\mathrm{Thm}_T$ を順番にリストさせ、$\alpha(\bar{z})$ のコードを待ちます。コードが最初に $W_e$ に表示される場合は、$0$ が出力されます。 $\mathrm{Thm}_T$ に最初に出現した場合は、$1$ を出力します。 s-m-n 定理により、$f$ は合計であり、計算可能です。 @prop:cenum-parameters は、$\varphi_{n(e)} = \varphi_{f(n(e), e)}$ と合計計算可能な $n$ を与えます。 $\alpha(\bar{d})$のコードを$d = n(e)$とし、$p(e)$とします。

$W_e \subseteq \overline{\mathrm{Thm}_T}$ にしましょう。 $p(e) \in W_e$の場合、コードは$\mathrm{Thm}_T$には表示されないため、$\varphi_d(d) = 0$になります。次に、$d \in A$、$T \vdash \alpha(\bar{d})$、つまり $p(e) \in \mathrm{Thm}_T$、矛盾しています。 $p(e) \in \mathrm{Thm}_T$の場合、コードは$W_e$には表示されないので、$\varphi_d(d) = 1$になります。次に、$d \in B$ と $T$ は、一貫性に対して $\alpha(\bar{d})$ と $\neg \alpha(\bar{d})$ の両方を証明します。ということで$p(e) \in \overline{\mathrm{Thm}_T} \setminus W_e$。
:::

これにより、@thm:ginc-undecidable がより鮮明になります。次の定理によれば、$\mathrm{Thm}_T$ は $K$ と同じくらい硬くなります。

::: theorem thm:tdeg-myhill-creative (Myhill) {lean="none: the proof is long and is left to a later pass"}
クリエイティブ セット $C$ は $1$ 完全です: すべての c.e. に対して $A \le_1 C$ $A$を設定します。それで、C.E. set $C$ 以下は同等です: $C$ はクリエイティブ、$K \le_m C$、および $K \le_1 C$。
:::

まず生産関数を単射関数にします。 s-m-n 定理により、$W_{g(e)} = W_e \cup \{ p(e) \}$ を含む合計計算可能な $g$ が存在します。 $W_e \subseteq Y$ の場合、$k$、$k$ ごとに $W_{g^k(e)} = W_e \cup \{ p(g^j(e)) : j < k \} \subseteq Y$ の帰納法によります。各 $p(g^k(e))$ は $Y \setminus W_{g^k(e)}$ 内にあるため、これらの値はペアごとに異なり、$Y \setminus W_e$ 内にあります。

::: lemma lem:tdeg-injective (An injective productive function) {lean="none: the proof is long and is left to a later pass"}
すべての生産セット $Y$ には単射生産関数があります。
:::

::: proof
上記のように、$p$ が $Y$ および $g$ に対して生産的であるとします。 $e$ の再帰によって $q(e)$ を定義します。 $q(e)$ は、$q(0), \dots, q(e - 1)$ に含まれない $p(e), p(g(e)), \dots, p(g^e(e))$ の最初のものです。そのような値がない場合、$q(e)$ は $q(0), \dots, q(e - 1)$ の中で最も小さい番号になります。したがって、$q$ は合計、計算可能、および単射的です。 $W_e \subseteq Y$ の場合、$e + 1$ の値は個別であるため、そのうちの 1 つが $q$ の $e$ の以前の値の中に含まれず、$q(e)$ は値 $p(g^k(e)) \in Y \setminus W_e$ になります。
:::

::: proof (@thm:tdeg-myhill-creative の証明)
$p$ を $\overline{C}$ の単射生産関数とし、$A$ を c.e. とします。 s-m-n 定理により、$x$ 上の $P_{f(z, y)}$ は、$y$ が $A$ に現れるまで待機し、$x = p(z)$ の場合は停止し、そうでない場合はループする、計算可能な合計 $f$ が存在します。つまり、$y \in A$の場合は$W_{f(z, y)} = \{ p(z) \}$、$y \notin A$の場合は$W_{f(z, y)} = \emptyset$となります。 @prop:cenum-parameters から $n$ を取り、$W_{n(y)} = W_{f(n(y), y)}$ とします。その証明により、$n(y) = d(v(y))$ が得られます。ここで、$d$ と $y \mapsto v(y) = s^1_1(b, y)$ は単射法 (@exr:halt-smn-length) です。したがって、$h = p \circ n$ は合計、計算可能、および単射的です。

$y \notin A$なら$W_{n(y)} = \emptyset \subseteq \overline{C}$、つまり$h(y) \in \overline{C}$。 $y \in A$の場合は$W_{n(y)} = \{ h(y) \}$。 $h(y) \in \overline{C}$なら$W_{n(y)} \subseteq \overline{C}$なので$h(y) \notin W_{n(y)}$、矛盾してます。つまり$h(y) \in C$。したがって、$h$ は、$A$ から $C$ への 1 対 1 の縮小です。

同等の場合: クリエイティブ セットは $1$ 完全なので、$K \le_1 C$ になります。 $K \le_1 C$ は $K \le_m C$ を与えます。および $K \le_m C$ と $C$ c.e. @prop:tdeg-k-creative によって $C$ がクリエイティブになります。
:::

::: check chk:tdeg-creative
1. $\mathbb{N}$ は生産的ですか? $\emptyset$ですか？
2. @prop:tdeg-theory-creative の証明は $T$ の一貫性をどこで使用しますか?
3. @lem:tdeg-injective では、$W_e \subseteq Y$ と値 $p(g^k(e))$ が異なるのはなぜですか?
:::
