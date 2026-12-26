---
title: ソリューション
---

## 自分自身を確認してください

::: answer chk:absm-opening
1. 3つ。ペア $\{a, b\}$ は、$a, b \in V_2 = \{0, 1\}$ のときにちょうど $V_3$ になります。ペアは $\{0\}$、$\{1\}$、$\{0, 1\}$ です。
2. $V_3$ では、これは false です。その要素 $0$、$1$、$\{1\}$、および $2$ には、0、1、1、2 の要素があります。 $V_4$ では、たとえば $\{0, 1, 2\}$ ではこれが当てはまります。
3. $1 = \{0\}$ と $\{0, 2\}$ を設定します。 2 番目のセットの要素 $2$ は $\{0, 1, \{0, 2\}\}$ にないため、両方のセットには要素 $0$ のみがあります。
:::

::: answer chk:absm-relativization
1. 最初の $\varphi$ は $\exists y\, \forall z\, (z \in y \leftrightarrow \forall u\, (u \in z \to u \in x))$ です。つまり、$\varphi^M$は
$$ \exists y\, \Bigl( y \in M \wedge \forall z\, \bigl( z \in M \to ( z \in y \leftrightarrow \forall u\, (u \in M \to (u \in z \to u \in x)) ) \bigr) \Bigr) . $$
2. はい。文は$\exists x \in M\ \forall y \in M\ (y \notin x)$です。 $0 \notin M$ 以降、セット $1 = \{0\}$ は $x$ になります。中から見ると空っぽに見えます。
3. $T$ が $\exists x\, (x \in N)$ を証明するという仮説は失敗します。 $N = \emptyset$ の場合、$\forall$ で始まる各文は true です。したがって、$\forall$ で始まる公理はすべて true になります。無限の公理は $\exists$ で始まりますが、これは偽です。文 $\exists x\, (x = x)$ は、論理的に証明されていますが、この $N$ についても偽です。
:::

::: answer chk:absm-axioms
1. ペアリングは true です。$a, b \in \omega$ の場合は、$c = \max(a, b) + 1$ を使用します。 $\bigcup n \subseteq n$ 以降、Union は true です。分離は false です。$2$ のサブセット $\{1\}$ は、「$x$ は空ではありません」によって定義されており、$\{1\}$ は自然数ではありません。
2. $\mathbb{R}$ は数えられないため、$H(\omega_1)$ には含まれません。カットは有理数のセットです。それぞれの有理数は遺伝的に可算であり、カットはそれらの可算セットです。したがって、それぞれの実数は、@lem:absm-h-kappa のパート 3 による $H(\omega_1)$ にあります。
3. 交換。 $A = \omega$ を考えて、$\psi(n, y)$ に $y = \omega + n$ と言わせます。 $V_{\omega + \omega}$ にはそれぞれの値が存在しますが、それらすべてを含むセットは少なくとも $\omega + \omega$ のランクを持ちます。 $H(\omega_1)$ では、集合 $\{\omega + n : n \in \omega\}$ は可算順序数の可算集合であるため、そこにあります。
:::

::: answer chk:absm-delta-zero
1. 「$z = x \cap y$」は$\forall u \in z\ (u \in x \wedge u \in y) \wedge \forall u \in x\ (u \in y \to u \in z)$です。 「$x$はシングルトン」は$\exists y \in x\ \forall u \in x\ (u = y)$です。
2. 「$x$ から $y$ への全単射 $f$ がある」ステートメントは $\Sigma_1$ であり、「$f$ は $x$ から $y$ への全単射である」は $\Delta_0$ です。つまり上向き絶対です。 ZFC の可算推移モデル $M$ があるとします。この場合、ステートメントは $M$ に対して絶対的ではないため、@cor:absm-sigma-one では、ZFC の $\Pi_1$ 式と同等ではなくなります。 $M$ の場合、$\omega$ および $\omega_1^M$ のように、$M$ ではなく、$\mathbf{V}$ では同数である無限セットが含まれます。
3. はい。 「$\alpha$は枢機卿」は$\Pi_1$です。関数 $f \in M$ が $\alpha$ の要素を $\alpha$、次に $f \in N$ にマップする場合、そこでも同じことが行われます。したがって、ステートメントは $N$ から $M$ になります。
:::

::: answer chk:absm-recursion
1. 最小のドメインは $\{x\} \cup \operatorname{TC}(x) = \{0, 1, \{1\}, \{\{1\}\}, x\}$ です。近似値は次のとおりです。
$$ \{(0, 0), \ (1, 1), \ (\{1\}, 2), \ (\{\{1\}\}, 3), \ (x, 4)\} . $$
2. 順序数の合計は、@prop:absm-recursive-notions では絶対関数であり、@def:absm-absolute では、$M$ の要素の値は $M$ になります。 $\omega \in M$、$\omega + \omega \in M$としても。
3. 証明では、$y \mathrel{R} x$ の場合は常に、関数 $\rho \in M$ と $\rho(y) < \rho(x)$ が必要です。 $\rho(0) > \rho(2) > \rho(4) > \cdots$ は順順序数の減少シーケンスになるため、$M$ 内にも外部にもそのような関数はありません。失敗するステップは、$M$ 内の再帰です。その証明は近似を構築し、近似が到達しない点のセット $X$ を切り出します。 $\mathbf{V}$ では、この $X$ が偶数の集合になります。 $M$ にはこの集合も近似も存在しないため、$M$ では証明を行うことができません。
:::

::: answer chk:absm-well-founded-sets
1. $\emptyset$ は $\mathrm{WF}$ 内にあります。また、$b \ne a$ 以降、$a \cap b$ は空であるため、$\mathrm{WF}$ にあります。セット $a$ は次ではありません: $b \in a$ および $a \in b$ 以来、$\{a, b\}$ には $\in$ 最小要素がありません。集合 $\{a, 1\}$ には要素 $a \notin \mathrm{WF}$ があり、$\mathrm{WF}$ は推移的です。したがって、$\{a, 1\}$ は $\mathrm{WF}$ にはありません。
2. @lem:absm-wf のパート 2 では、$x$ の要素のランクがセットを形成する必要があります。分離、ペアリング、結合、冪集合、交換、選択の手順はその部分を使用します。すべての順序数に対する再帰によるステージ $V_\alpha$ の定義にも置換が必要です。
3. $V_\alpha$ の ZF の各公理を証明する理論 $T$ が必要です。 1 つの $\alpha$ とすべての公理について、根拠のない ZF は、矛盾がないとしても、そのような段階が存在することを証明しません。このような証明は、ゲーデルの第 2 定理に対して ZF の一貫性を与えることになります。
:::

::: answer chk:absm-ctm
1. 崩壊。モストウスキーの定理には外延関係が必要であり、これが $N$ における外延性の公理です。
2. $\omega \cap N = \{0, 1\}$ 以降、$\pi(0) = 0$、$\pi(\{0\}) = \{0\} = 1$、$\pi(\omega) = \{\pi(0), \pi(1)\} = 2$ があります。 $N$ は基本サブモデルではありません。 $\omega \in V_\beta$ を含む各 $V_\beta$ では、セット $2$ を定義できるため、それは $N$ になります。
3. $M$ には、要素数の帰納法により、$M$ のペアとユニオンを使用して、自然数の各有限セットが含まれます。プログラムがリストする各セットも含まれます。 「プログラム $p$ は $n$ をリストします」は、有限計算が存在することを示しています。このような計算は自然数でコード化できるため、ステートメントは $M$ でも同じ意味を持ち、分離すると集合が得られます。
4. ZFC は、有限リストごとに、このリストにモデルがあることを証明します。これはリストごとに 1 つの定理であり、無限に多くの証明があります。 ZFC 内のコンパクト性には、「ZFC の公理の有限リストにはそれぞれモデルがある」という一文が必要です。無限に多くの別個の定理から、ZFC は 1 つの有限な証明でこの文を導き出すことはできません。 @prop:absm-no-modelでは、一貫性があるとしても証明できません。
:::

::: answer chk:absm-elementary-submodels
1. いいえ、$\delta_X \notin X$: $\delta_X = X \cap \omega_1$ は可算順序数であるため、$\delta_X \in X$ は $\delta_X \in \delta_X$ になります。 $2^{\aleph_0} \le \aleph_1$ の場合、セット $\mathcal{P}(\omega)$ は正確に $H(\omega_2)$ にあります。したがって、CH が true の場合、$\mathcal{P}(\omega)$ は $H(\omega_2)$ で定義でき、それは $X$ になります。 CH が false の場合、$H(\omega_2)$ にもありません。
2. $\alpha < \delta_X$ にしましょう。続いて$\alpha \in X$。セット $f(\alpha)$ は、$f$ と $\alpha$ から定義できるため、$f(\alpha) \in X$ になります。同じく$f(\alpha) < \omega_1$なので$f(\alpha) \in X \cap \omega_1 = \delta_X$。
3. $X$そのものです。 $X$ の各要素は可算であるため、$X$ は @prop:absm-submodels のパート 1 によって推移的であり、推移集合の崩壊が恒等式です。
:::

::: answer chk:absm-computing
1. $9 = 8 + 1 = 2^3 + 2^0$なので、セットは$\{0, 2\}$です。 $1 \in 2$ および $1$ は要素ではないため、推移的ではありません。
2. $V_3$ では、これは false です。$\{1\}$ は空ではなく、その唯一の要素 $1$ は空ではありません。 $\{0, 1\}$ では、空でないセットは $1 = \{0\}$ だけであるため、これは当てはまります。
3. $M$ には空ではない要素があります。その中で最もランクの低い 1 つ、$x$ を取り上げます。 $x$ の各要素は $M$ にあり、ランクが小さいため、空になっています。ということで$x = \{0\} = 1$。
:::

## 演習

::: solution exr:absm-union
1. $V_3 = \{0, 1, \{1\}, 2\}$。その要素の結合は $0 \cup \{0\} \cup \{1\} \cup \{0, 1\} = \{0, 1\} = 2$ です。一般的には $A \in V_4$ とします。次に、$A \subseteq V_3$、$A$ の要素の各要素が $V_2$ にあります。したがって、$\bigcup A$ は $V_2$ のサブセットであり、$V_3 \subseteq V_4$ にあります。 @prop:absm-axiom-tests のパート 4 までに、この公理は真実です。
2. $A = \{1, \{1\}\}$ にしましょう。続いて$\bigcup A = \{0\} \cup \{1\} = \{0, 1\}$。セットの要素 $u$ には、$0$ と $1$ が含まれている必要があります。ただし、$0$ には要素がありません。$1$ には $0$ のみがあり、$\{1\}$ には $1$ のみがあり、$\{1, \{1\}\}$ には $0$ は含まれません。したがって、そのような$u$は存在しません。
:::

::: solution exr:absm-code
$\{1\}$のコードは2なので、$\{0, \{1\}\}$のコードは$2^0 + 2^2 = 5$となります。逆方向の場合は、$20 = 2^4 + 2^2$。コード 2 は $\{1\}$ に属し、コード $4 = 2^2$ は $\{\{1\}\}$ に属します。つまり、20は$\{\{1\}, \{\{1\}\}\}$のコードになります。 2 つのセットはどちらも推移的ではありません。両方とも要素 $\{1\}$ を持ち、$1$ はそれらの要素ではありません。
:::

::: solution exr:absm-natural
自然数は、$\in$ によって線形に順序付けされた推移的な集合 $x$ であり、$x$ および $x$ の各要素は空または後継になります。 $Z(y)$を式とします
$$ \forall u \in y\ (u \ne u) \ \vee\ \exists u \in y\ \forall v \in y\ (v \in u \vee v = u) . $$
順序数 $y$ の場合、$y$ が空であるか、最大の要素があることを示します。したがって、式は次のとおりです
$$ \forall y \in x\ \forall z \in y\ (z \in x) \ \wedge\ \forall y \in x\ \forall z \in x\ (y \in z \vee y = z \vee z \in y) \ \wedge\ Z(x) \ \wedge\ \forall y \in x\ Z(y) . $$
すべての量化子は有界です。 $x = \{1\}$ の場合、最初の部分は false です。$y = 1$ と $z = 0$ には $z \in y \in x$ と $z \notin x$ があります。他の部分は真実です。
:::

::: solution exr:absm-pairing-infinity
$V_\omega$はそんなセットです。 $a, b \in V_n$ の場合は $\{a, b\} \in V_{n+1}$ なので、ペアリングは true になります。帰納集合は無限であり、$V_\omega$ の各要素は有限であるため、無限大は false です。

このような集合は有限で空でないことはできません。 $a$ を有限推移集合 $M \neq \emptyset$ の最大ランクの要素とする。 $c \in M$ と $a \in c$ をセットすると、ランクが大きくなります。したがって、$a, a$ のペアリングは false です。空集合ではペアリングは真ですが、モデルとしてカウントしません。
:::

::: solution exr:absm-onto
「$f$ は関数です」は、@prop:absm-basic-notions による $\Delta_0$ です。一般に、$f$ のペアの座標には 3 つの境界が必要です。式の残りの部分は、$f$ の各ペアが $a$ から $b$ に進み、各 $x \in a$ が値を持ち、各 $y \in b$ が値であることを示しています。
$$ \forall p \in f\ \exists x \in a\ \exists y \in b\ (p = (x, y)) \ \wedge\ \forall x \in a\ \exists p \in f\ \exists y \in b\ (p = (x, y)) \ \wedge\ \forall y \in b\ \exists p \in f\ \exists x \in a\ (p = (x, y)) . $$
ここでは、3 つのセットがすべて与えられているため、境界は $a$ と $b$ になります。

例として、$a = b = 1$ と $f = \{(0, 0)\}$ を考えます。これは、$1$ を $1$ にマップします。 $M' = \{0, 1, f\}$にしましょう。 $f$ の唯一の要素は $(0, 0) = \{1\}$ のペアであり、$M'$ にはありません。したがって、$M'$ の内部から見ると、セット $f$ は空になります。 $y = 0 \in b$ の場合、$M'$ には $p \in f$ はなく、最後の部分は false です。
:::

::: solution exr:absm-countable
1. 「$x$ は可算です」は、$x$ から $\omega$ への 1 対 1 関数 $f$ があることを示します。 $f \in M$ を $M$ の意味での関数とします。 「$x$ から $\omega$ への 1 対 1 関数」は、$M$、$N$、および $f \in N$ にとって絶対です。したがって、$f$ は、$x$ が $N$ で可算であることを示しています。
2. $M$ を ZFC の可算推移モデルとし、$x = \omega_1^M$ を $M$ で不可算な最小順順序数とします。これは可算集合 $M$ の部分集合であるため、$\mathbf{V}$ で可算です。定義上、$M$ では数えられません。
3. 上向き絶対式の否定は下向き絶対です。したがって、「$x$ は数えられません」は $N$ から $M$ に下がります。
:::

::: solution exr:absm-h-omega
@lem:absm-h-kappa のパート 1 と $\kappa = \omega$ により、$H(\omega) \subseteq V_\omega$ が得られます。他の包含については、$x \in V_\omega$ とします。次に、$n$ の場合は $x \in V_n$ です。集合 $V_n$ は推移的であるため、$\operatorname{TC}(x) \subseteq V_n$ になります。有限集合には有限べき乗集合があるため、帰納法により $V_n$ は有限になります。したがって、$\operatorname{TC}(x)$ は有限であり、$x \in H(\omega)$ です。

$V_\omega$ の各要素は有限であるため、無限の公理は偽です。 ZFC の他の公理はすべて真です (@thm:zfc-hf-model)。これは、数えられない $\kappa$ を必要とする @thm:absm-h-kappa と矛盾しません。
:::

::: solution exr:absm-h-omega-one
*下限。* $\omega$ の各サブセットは $H(\omega_1)$ にあるため、$|H(\omega_1)| \ge 2^{\aleph_0}$ になります。

*上限。* $x \in H(\omega_1)$ とします。集合 $\{x\} \cup \operatorname{TC}(x)$ は可算で空ではないため、$\omega$ からそれに関数 $f$ が追加されます。 $f$ を $f(0) = x$ で取得できます。しましょう
$$ E = \{(m, n) \in \omega \times \omega : f(m) \in f(n)\} . $$
$E$ が $x$ を決定すると主張します。セット $\{x\} \cup \operatorname{TC}(x)$ にはその要素の要素が含まれており、$f$ がその上にあります。つまり、$n$ ごとに $f(n) = \{f(m) : m \mathrel{E} n\}$ になります。 $f'$ と $x'$ が同じ関係 $E$ になるとします。 $f \ne f'$ の場合、$\operatorname{rank}(f(n))$ ができるだけ小さくなるように、$n$ と $f(n) \ne f'(n)$ を組み合わせます。 $m \mathrel{E} n$の場合、$f(m)$のランクが小さいため、$f(m) = f'(m)$となります。それから
$$ f(n) = \{f(m) : m \mathrel{E} n\} = \{f'(m) : m \mathrel{E} n\} = f'(n) , $$
それは矛盾です。つまり、$f = f'$と$x = f(0) = f'(0) = x'$です。

選択公理を使用して、各 $x$ に対して 1 つの $f$ を選択します。これにより、$H(\omega_1)$ から $2^{\aleph_0}$ 要素を持つ $\mathcal{P}(\omega \times \omega)$ への 1 対 1 関数が得られます。
:::

::: solution exr:absm-v-omega-one
$A$ を、$\omega$ を適切に順序付けるすべての関係 $W \subseteq \omega \times \omega$ のセットとする。ランクは $\omega + \omega$ よりも低いため、$A \in V_{\omega_1}$ になります。 $\psi(W, \alpha)$を式「$\alpha$は順序数で、$(\omega, W)$から$(\alpha, \in)$への同型$f$がある」とする。

$W \in A$ の場合、注文タイプ $\alpha$ は可算順序数であるため、$\alpha \in V_{\omega_1}$ になります。同型 $f$ は $\omega \times \alpha$ のサブセットであるため、そのランクは可算であり、$f \in V_{\omega_1}$ です。 $\psi$の「ある」以降の部分は$\Delta_0$の式として書くことができます。したがって、$\psi$ は、$V_{\omega_1}$ と $\mathbf{V}$、これらの $W$ とすべての $\alpha < \omega_1$ で同じ意味になります。各 $W \in A$ には、そのような $\alpha$ が 1 つだけ存在します。

$V_{\omega_1}$ で置換が true であるとします。次に、一部の $B \in V_{\omega_1}$ にはこれらすべての注文タイプが含まれます。無限の $\alpha < \omega_1$ ごとに、$\omega$ から $\alpha$ への全単射により、タイプ $\alpha$ の関係 $W \in A$ が得られます。したがって、$B$ にはすべての無限の可算順順序数と $\operatorname{rank}(B) \ge \omega_1$ が含まれます。これは、$V_{\omega_1}$ の要素では false です。
:::

::: solution exr:absm-intersection
1. $M$ と $N$ が推移的であるため、セット $M \cap N$ は推移的です。 $a, b \in M \cap N$にしましょう。次に、$\{a, b\}$ は $M$ と $N$ にあるため、$M \cap N$ にあります。 @prop:absm-axiom-tests のパート 3 では、ペアリングは true です。
2. $\omega$ では $c = \max(a, b) + 1$ を取ります。 $N$ の場合、まず各 $N_n$ は推移的です。これは $N_0$ にも当てはまり、新しい要素 $N_n$ の要素は $N_n$ にあります。したがって、$N$ は推移的です。 $a, b \in N$ の場合、両方とも $N_n$ および $N_n \in N$ にあります。したがって、$N$ではペアリングが真になります。

$N$ の要素 $N_n$ には、順序数ではない $\{1\}$ が含まれています。したがって、$N_n$ は順序数ではなく、$N_n \notin \omega$ になります。 $\{1\} \notin \omega$も。つまり$\omega \cap N = \{0, 1\} = 2$。 $2$ の要素には $1$ が含まれていないため、$1, 1$ のペアリングは false になります。 $\omega$ では、このペアの証人は $2$ で、$N$ では $N_0$ であり、2 つのモデルには共通の証人がありません。
:::

::: solution exr:absm-cofinality
1. $\mu = \operatorname{cf}^M(\lambda)$ にしましょう。 $\mu$ から $\lambda$ への関数 $f \in M$ があり、その範囲は $\lambda$ で無制限です。これは、$f$、$\mu$、$\lambda$ に関する $\Delta_0$ ステートメントです。各 $\beta \in \lambda$ について、$f$ の一部の値が $\beta$ 以上です。したがって、$N$ および $f \in N$ にも当てはまります。 $N$ の共終性は、$N$ のそのような関数との最小順序数であるため、$\operatorname{cf}^N(\lambda) \le \mu$ になります。

$\lambda$ が $N$ の通常の基数である場合、$\lambda = \operatorname{cf}^N(\lambda) \le \operatorname{cf}^M(\lambda) \le \lambda$。したがって、$\operatorname{cf}^M(\lambda) = \lambda$、および $\lambda$ は、$M$ の通常の枢機卿です。
2. $M$ を ZFC、$N = \mathbf{V}$、$\lambda = \omega_1^M$ の可算推移モデルとする。 $M$では後継枢機卿なので$\operatorname{cf}^M(\lambda) = \lambda$。 $\mathbf{V}$ では、可算極限順順序数であるため、その共終性は $\omega$ になります。
:::

::: solution exr:absm-height
1. $\beta \in M$ が順序数で、$\gamma < \beta$ の場合、$M$ は推移的であるため、$\gamma \in M$ になります。したがって、$M$ の順序数は、$\alpha$ および $M \cap \mathbf{Ord} = \alpha$ の下の順序数とまったく同じです。順序数 $\beta$ のランクは $\beta$ なので、$\beta < \omega + \omega$ の場合は正確に $\beta \in V_{\omega + \omega}$、ここでは $\alpha = \omega + \omega$ になります。 $H(\omega_1)$ の場合、@lem:absm-h-kappa のパート 2 により、$\alpha = \omega_1$ が得られます。
2. @prop:absm-recursive-notions により、3 つの機能は $M$ に対して絶対的になります。したがって、$M$ の順序数におけるそれらの値は $M$ の要素であり、それらは $\alpha$ より下の順序数です。 $\omega \in M$、$\omega^\omega \in M$、つまり$\alpha > \omega^\omega$。順序数の $\alpha$ も、それぞれの $\omega^{\omega^\omega}, \omega^{\omega^{\omega^\omega}}, \dots$ より大きくなります。
:::

::: solution exr:absm-compute
このようなセットは 111 個あります。要素の数に応じて次のようになります。

|要素 | 1 | 2 | 3 | 4 | 5 | 6 |
|---|---|---|---|---|---|---|
|セット | 1 | 1 | 2 | 9 | 24 | 74 |

拡張性と基礎は 111 セットすべてに当てはまります。 15 では分離、107 では結合、6 では選択、$\{0\}$ では置換のみとなります。ここでのchoiceは選択機能を備えたフォームです。素のファミリの形式は、セットのうち 107 に当てはまります。ペアリング、冪集合、無限大はどれにも当てはまりません。これは@prop:absm-finite-modelsと一致します。

集合 $\{0\}$ は、9 つのうち 6 つという最も多くの公理を満たします。次に $\{0, 1\}$ のセットには 5 個が付属します。交換用のものがありません。パッケージ `examples/F9/models` の関数 `TestSmall` は、これらの数値をチェックします。
:::

::: solution exr:absm-lean
```lean
import Mathlib.SetTheory.ZFC.Rank

open Order

example (x y : ZFSet) :
    (ZFSet.pair x y).rank = succ (succ (max x.rank y.rank)) := by
  rw [ZFSet.pair, ZFSet.rank_pair, ZFSet.rank_singleton, ZFSet.rank_pair,
    ← succ_max, ← succ_max, max_eq_right (succ_le_succ (le_max_left _ _))]
```

最初の `rw` ステップでペアが展開されます。次の 3 つの手順により、$\operatorname{rank}(x) + 2$ と $\max(\operatorname{rank}(x) + 1, \operatorname{rank}(y) + 1) + 1$ の最大値が得られます。補題 `succ_max` は最大値から後続値を取り除き、最後のステップで小さい項を削除します。
:::

::: solution exr:absm-wrong-numbers
1. $E$ に十分な根拠を持たせてください。拡張性は $\Lambda$ にあるため、モストウスキーの定理は、$N$ 推移を伴う $(M, E)$ から $(N, \in)$ への同型写像 $\pi$ を与えます。 $(N, \in)$ では、要素 $\pi(\omega^M)$ は式「$x$ は極限順順序数であり、$x$ のどの要素も極限順順序数ではない」という式を満たします。この式は $\Delta_0$ なので、$\mathbf{V}$、$\pi(\omega^M) = \omega$ にも当てはまります。したがって、$\pi$ は、$n$ と $n \mathrel{E} \omega^M$ のセットから $\omega$ への同型写像です。
2. 新しい定数 $c$ を言語に追加します。 $T$ を $\Lambda$ とし、文 $c \in \omega$ と文 $c \ne n$ を $n = 0, 1, 2, \dots$ として、数値 $n$ の定義を書き出します。 @thm:absm-ctm により、$\Lambda$ には推移モデル $M_0$ があります。 $T$ の有限部分には、有限数の文 $c \ne n$ のみが含まれます。 $c$ に値として大きな自然数を与えると、$M_0$ からそのモデルが得られます。コンパクト性定理 (@thm:lsk-compactness) により、$T$ はモデル $(M, E)$ になります。

$n^M$ を、$(M, E)$ が $n$ に取る要素とします。 $M$ が間違った自然数を持たないと仮定し、$h$ を $M$ の数値から $\omega$ への同型写像とします。 $\Lambda$ は、$n$ の要素が $0, \dots, n-1$ であることを証明します。 $n$ の帰納法により、$h(n^M) = n$ が得られます。したがって、要素 $n^M$ は、$\omega$ のすべての値を受け取ります。ただし、$c^M \mathrel{E} \omega^M$、$c^M$ はそれぞれの $n^M$ とは異なるため、$h(c^M)$ は存在しません。これは矛盾です。したがって、$M$ には間違った自然数が含まれており、パート 1 までの関係 $E$ には十分な根拠がありません。
:::

::: solution exr:absm-inaccessible-ctm
$\kappa$ にアクセスできないようにします。 @thm:cum-inaccessible-model、$(V_\kappa, \in)$はZFCのモデルです。 @thm:lsk-downward により、$(N, \in) \preccurlyeq (V_\kappa, \in)$ を含む可算 $N$ が存在します。 ZFC のすべての公理は $N$ で真です。 $\in$ の関係は $N$ 上で十分に根拠があり、そこから拡張されます。 $N$ の崩壊は、$(N, \in)$ と同型の可算推移集合 $M$ です。したがって、ZFC の公理はすべて $M$ に当てはまります。

2 番目のステップでは、すべての式に対して 1 つのセット $N$ を同時に実行します。したがって、「ZFC のすべての公理は $V_\kappa$ において真である」は、集合 $V_\kappa$ における満足度についての 1 つの文でなければなりません。ここでは、公理ごとに 1 つの定理を持つスキーマでは十分ではありません。スキーマでは、有限リストごとにモデルが与えられますが、すべての公理に対して $N$ は与えられません。同じ証明は、$V_\alpha$ が ZFC のモデルであるなど、任意の $\alpha$ からも機能します。
:::

::: solution exr:absm-least-model
順序数 $\alpha$ が制限です。 $V_{\gamma + 1}$ では、$V_{\gamma + 1}$ の要素に $V_\gamma$ が含まれていないため、ペアリングは false になります。 $\operatorname{cf}(\alpha) > \omega$ だとします。

*ワンステップ* $\beta < \alpha$ とし、$\varphi(y, x_1, \dots, x_n)$ を式とします。このプロパティを持つ $\gamma < \alpha$ が存在することを示します。すべての $\bar{a} \in V_\beta$ について、$V_\alpha \models \exists y\, \varphi[\bar{a}]$ の場合、一部の $b \in V_\gamma$ については $V_\alpha \models \varphi[b, \bar{a}]$ です。 $V_\beta$ からのすべての $n$ タプルのセット $A$ は $V_\alpha$ にあります。 $\bar{a} \in A$ を最下位の証人 $b$ に送信し、存在しない場合は $0$ に送信する関数を $V_\alpha$ で定義できます。 $V_\alpha$ に置き換えると、その範囲は $V_\alpha$ の要素のサブセットになります。したがって、範囲は $\alpha$ より下の順序数によって制限され、$\gamma$ になります。 $g_\varphi(\beta)$ をそのような $\gamma$ の中で最も小さいものとします。

*無限に多くのステップ。* $\beta_0 = \omega$ とし、$\beta_{n+1}$ を $\beta_n + 1$ とすべての $g_\varphi(\beta_n)$ の最高値とします。計算式は数え切れないほどあり、$\operatorname{cf}(\alpha) > \omega$ となります。つまり、$\beta_{n+1} < \alpha$、そして$\beta = \sup_n \beta_n < \alpha$です。

*矛盾。* Tarski と Vaught のテストを使用します。 $\bar{a} \in V_\beta$ と $V_\alpha \models \exists y\, \varphi[\bar{a}]$ とします。有限個のパラメータは一部の $V_{\beta_n}$ にあるため、$V_{\beta_{n+1}} \subseteq V_\beta$ に証人が存在します。つまり、$V_\beta \preccurlyeq V_\alpha$、$V_\beta$ は ZFC のモデルです。しかし、$\beta < \alpha$、$\alpha$の選択に反対します。つまり$\operatorname{cf}(\alpha) \le \omega$、そして$\alpha$が限界なので$\operatorname{cf}(\alpha) = \omega$となります。
:::

::: solution exr:absm-quine-atom
各$x$には$F(0) = 1$、$F(1) = 0$、$F(F(x)) = x$があります。 $x \mathrel{E} y$ の場合、$x$ を $y$ の *$E$ 要素* と呼びます。したがって、$F(y)$ は、$y$ の $E$ 要素のセットです。

1. $x \mathrel{E} 0$ は $x \in F(0) = 1 = \{0\}$ を意味するため、$x = 0$ になります。 $F(1) = 0$ 以降、セット $1$ には $E$ 要素がありません。したがって、$1$ は新しい世界の空のセットであり、$0$ はそれ自体が唯一の要素を持つそこにあるセットです。
2. セット $s$ の場合は、$y = F(s)$ を使用します。したがって、$x \mathrel{E} y$ は $x \in F(F(s)) = s$ を意味します。 $y'$ が $y$ と同じ $E$ 要素を持つ場合、$F(y') = F(y)$、つまり $y' = F(F(y')) = F(F(y)) = y$ になります。これは$E$の拡張性です。したがって、新しい世界では、各セット $s$ の名前は $F(s)$ になります。
3. それぞれの場合において、ZF 内にセット $s$ を形成し、その名前を $F(s)$ とします。
- *ペアリング:* $s = \{a, b\}$。
- *組合:* $s = \bigcup \{F(y) : y \in F(A)\}$。次に、一部の $y \mathrel{E} A$ が $z \mathrel{E} y$ の場合に限り、$z \in s$ になります。
- *冪集合:* $x$ の各 $E$ 要素は、$F(x) \subseteq F(A)$ の場合に限り、$A$ の $E$ 要素になります。ということで冪集合と交換でセットになった$s = \{F(t) : t \subseteq F(A)\}$。
- *分離:* $s = \{x \in F(A) : \varphi^E(x, \bar{p})\}$。
- *置換:* $\psi^E$ が各 $x \in F(A)$ に対して 1 つの $y$ を与えるようにします。式 $\psi^E$ を置き換えることにより、これらの $y$ の集合 $s$ が存在します。
4. *無限。* 新しい世界の空集合である $x_0 = 1$ と $x_{n+1} = F(F(x_n) \cup \{x_n\})$ とします。 $x_{n+1}$ の $E$ 要素は、$x_n$ および $x_n$ 自体の $E$ 要素であるため、$x_{n+1}$ は、新世界における $x_n$ の後継になります。 $s = \{x_n : n \in \omega\}$ という名前はそこにある帰納的なセットです。

*選択* 新しい世界では、$A$ の $E$ 要素 $y$ が空でなく、素であるものとします。この場合、$F(y)$ と $y \in F(A)$ のセットは空ではなく、素です。選択により、正確に 1 つの要素でそれぞれを満たすセット $s$ があり、$F(s)$ は新しい世界でこれを行います。
5. $S$ を根拠のない ZF とし、文 $\exists x\, (x = \{x\})$ を追加します。パート 1 では、$E$ のこの文を $x = 0$ で証明し、パート 2 ～ 4 では、$E$ の他の公理を証明します。 $S$ が矛盾しているとします。公理 $\sigma_1, \dots, \sigma_k$ または $S$ からの矛盾の導出では、各原子式 $x \in y$ を式 $x \in F(y)$ に置き換えます。論理規則では原子式の内部は調べられないため、これは必要に応じてバインドされた変数を変更した後の $\sigma_1^E, \dots, \sigma_k^E$ からの派生です。 ZF はそれぞれの $\sigma_i^E$ を証明しているため、ZF は矛盾しています。

これは、小さいクラスの代わりに $\in$ の新しい意味をもつ @thm:absm-relative-consistency の引数です。 $E$ の基礎は false です。セット $0$ には $E$ 要素 $0$ のみがあり、2 つは共通の $E$ 要素 $0$ を持ちます。
:::
