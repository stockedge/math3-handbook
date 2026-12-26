---
title: ソリューション
---

## 自分自身を確認してください

::: answer chk:fnam-opening
1. 内部名 $\{(\emptyset, a)\}$ の値は、$G_a$ の場合は $1$、$G_b$ の場合は $0$ です。したがって、値は $\{1\}$ と $\{0\} = 1$ になります。
2. $\{(\{(\emptyset, \mathbb{1})\}, a)\}$。
3. 1 つの条件には $2$ という名前があり、$\emptyset$ と $\{(\emptyset, \mathbb{1})\}$ があり、$n$ 条件には $2^n$ という名前があります。
:::

::: answer chk:fnam-names
1. $\check{3} = \{(\check{0}, \mathbb{1}), (\check{1}, \mathbb{1}), (\check{2}, \mathbb{1})\}$。レベルは$3$です。
2. $\dot{G} = \{(\check{\mathbb{1}}, \mathbb{1}), (\check{a}, a), (\check{b}, b)\}$。 $G_a$ の場合、最初の 2 つのエントリがカウントされ、値は $\{\mathbb{1}, a\} = G_a$ になります。
3. $\{(\check{n}, \{(n, 0)\}) : n \in \omega\}$。 $n$ごとに$g$が定義されているため、$G$には$\{(n, 0)\}$または$\{(n, 1)\}$のいずれかが入ります。
4. パート 2 では、$\sigma \in \operatorname{dom}(\tau)$ は $M$ になければならないため、パート 3 では、$\alpha \le \operatorname{rank}(\tau) \in M$ は $\alpha \in M$ を与える必要があるためです。
:::

::: answer chk:fnam-forcing
1. これは $\check{1} \in \dot{c}$ を強制法し、「$\dot{c}$ には少なくとも 2 つの要素がある」ことを意味します。 $\check{2} \in \dot{c}$は決まりません。否定を強制法するため、$\dot{c} = \check{\omega}$ が決定されます。$c$ は $M$ に含まれず、$\omega$ は含まれます。
2. $b$ のみが $\tau = \check{0}$ を強制法し、$a$ のみが $\tau = \check{1}$ を強制法します。条件 $\mathbb{1}$ はどちらも強制法しません。
3. 共通の拡張子 $r$ は、@lem:fnam-forces-rules のパート 1 により、$\varphi$ および $\neg \varphi$ を強制法します。これはパート 2 に反します。
:::

::: answer chk:fnam-star
1. $\sigma = \{(\emptyset, a)\}$ と $\tau = \{(\emptyset, b)\}$ とします。 $q = a$ のみが $q \Vdash^* \emptyset \in \sigma$ を満たし、$q = b$ のみが $q \Vdash^* \emptyset \in \tau$ を満たします。各 $p$ の下には $a$ または $b$ があり、この 2 つは一致しません。したがって、方程式を満たす $p$ はなく、すべての $p$ はその否定を満たします。
2. 条項 1 では、$\sigma = \sigma$ の 2 つのメンバーシップ ステートメントは同じです。 $(\sigma, r) \in \tau$ と $p \le r$ とします。各 $q \le p$ は $q \le r$ および $q \Vdash^* \sigma = \sigma$ を満たします。したがって、条項 2 のセットにはすべての $q \le p$ が含まれます。
3. $p \Vdash^* \neg \neg \varphi$ は、$q \Vdash^* \neg \varphi$ を満たす $q \le p$ が存在しないことを示しています。 @lem:fnam-star-rules のパート 3 により、$p \Vdash^* \varphi$ が得られます。逆に、$p \Vdash^* \varphi$ の場合、各 $q \le p$ は $\varphi$ を満たしますが、パート 4 では $\neg \varphi$ を満たしません。
:::

::: answer chk:fnam-theorem
1. セットは$D = \{p : p \Vdash^* \varphi \text{ or } p \Vdash^* \neg \varphi\}$です。 $M[G]$ で $\varphi$ が false の場合に必要になります。次に、$G$ のメンバーは $\varphi$ を満たさず、$G$ が $D$ を満たすため、一部のメンバーが $\neg \varphi$ を満たします。
2. フィルタ $\{\mathbb{1}\}$ の $\{(\emptyset, a)\}$ の値は $\emptyset$ です。したがって、「$\{(\emptyset, a)\} = \check{0}$」は値に対して true ですが、$a$ は否定を強制法するため、$\mathbb{1}$ は強制法しません。
3. 後半: $q$ と $q \Vdash^* \neg \varphi(\bar{\tau})$ という条件を含む汎用フィルターが必要です。
4. はい。 $p$ と $q$ の共通拡張 $r$ は、$\varphi$ と $\varphi \to \psi$ を強制法するため、$\psi$ を強制法します。
:::

::: answer chk:fnam-zfc
1. $\emptyset \ne \emptyset$ を強制法する条件はないため、$\emptyset$ のエントリはありません。条件 $a$ は $\check{1} \in \tau \wedge \check{1} \ne \emptyset$ を強制法します。 $\tau_{G_b} = \{\emptyset\}$ 以降、条件 $b$ および $\mathbb{1}$ には当てはまりません。つまり$\nu = \{(\check{1}, a)\}$。
2. 一般に、これらの名前は $M$ 内でセットを形成しません。 $\{\mathbb{1}, a, b\}$ と $\tau = \check{1}$ を考えてみましょう。名前 $\mu$ ごとに、名前 $\{(\emptyset, \mathbb{1}), (\{(\mu, b)\}, a)\}$ の値は両方のフィルターで $\{\emptyset\}$ になります。
3. 最後に。 $S$ の $\pi'$ という名前は、$y$ ではなく、条件 $p$ に対して選択されました。 $y$ はプロパティを持つ唯一のセットであるため、$\pi'_G = y$。
4. 最後のステップを除くすべてのステップは選択可能です。したがって、$M[G]$ は ZF の可算推移モデルです。
:::

::: answer chk:fnam-working
1. $\{(\check{0}, q_0), (\check{0}, q_1), (\check{1}, q_1)\}$、$q_0 = \{(0, 1)\}$ と $q_1 = \{(0, 0)\}$。最初のエントリは $\check{1}$ から取得され、他のエントリは $\check{2}$ から取得されます。
2. $\pi$ のエントリ内の各条件は $A$ のメンバーの下にあるため、値は $\emptyset$ です。
3. アンチチェーンは、$\emptyset$、$\{\mathbb{1}\}$、$\{a\}$、$\{b\}$、および $\{a, b\}$ です。素敵な名前が5つあります。
4. いいえ、2 つの条件は両立するためです。 $\{(\check{0}, \{(0, 1)\}), (\check{0}, \{(0, 0), (1, 1)\})\}$という名前が素敵ですね。各汎用フィルターの値は同じです。$g(0) = 1$ または $g(1) = 1$ の場合は $\{0\}$、そうでない場合は $\emptyset$ です。
:::

::: answer chk:fnam-metatheory
1. という仮定は必要ありません。 @thm:fnam-consistency によって、ZFC が一貫しているだけで十分であり、これがなければ ZFC がすべてを証明します。証明には公理の有限リストのモデルが使用され、ZFC はこれらのモデルが存在することを証明します。
2. 「$x$ は有限である」は $x \in M$ についても同じです。数値 $n$ を持つ全単射はペアの有限集合であるため、$M[G]$ 内にある場合は $M$ 内にあります。新しいサブセットがある場合、「$x$ は $\omega$ のすべてのサブセットのセットです」は、$M$ では true、$M[G]$ では false になります。
3. $\lVert \check{0} \in \dot{c} \rVert = \{p : p(0) = 1\}$、$(0, 1)$ のペアを含む条件のセット。補数は $\{p : p(0) = 0\}$ です。ドメイン内に $0$ がない条件はどちらのセットにも含まれません。
4. それ以外の場合は $\mathbb{1} \Vdash \neg \varphi$ であるため、これは $\emptyset$ ではありません。 $\mathbb{1}$ が含まれていないため、$\mathbb{P}$ ではありません。つまり、$0$と$1$の間の$\mathbb{B}$の要素になります。
:::

::: answer chk:fnam-computing
1. 値は$\{1, 2\}$です。 $1$と$2$のコードは$1$と$3$なので、コードは$2^1 + 2^3 = 10$となります。
2. $a_1$のみ。 $a_1$ のフィルターの値は $\{0\} = 1$、$a_2$ の場合は $\emptyset$、$b$ の場合は $\{1\}$ です。
3. この句は、指定された 1 つの条件セットが $p$ 以下に密であるかどうかのみを尋ねます。プログラムは、そのようなセットごとにこれを直接チェックします。
:::

## 演習

::: solution exr:fnam-level-three
レベルは $1$、$2$、$3$ です。

*$G_a$用。* $\sigma_{G_a} = \emptyset = 0$。 $\rho$ では両方のエントリがカウントされ、どちらも要素 $0$ を与えるので、$\rho_{G_a} = \{0\} = 1$ になります。 $\tau$ では、$\mathbb{1}$ と $a$ のエントリがカウントされるため、$\tau_{G_a} = \{1, 0\} = 2$ になります。

*$G_b$用。* $\sigma_{G_b} = \{\emptyset\} = 1$。 $\rho$ では、$\mathbb{1}$ のエントリのみがカウントされるため、$\rho_{G_b} = \{1\}$ になります。 $\tau$ では、$\mathbb{1}$ と $b$ のエントリがカウントされるため、$\tau_{G_b} = \{\{1\}, 1\}$ になります。
:::

::: solution exr:fnam-check-two
$\check{0} = \emptyset$ と $\check{1} = \{(\emptyset, \mathbb{1})\}$ なので、
$$ \check{2} = \{(\emptyset, \mathbb{1}), (\{(\emptyset, \mathbb{1})\}, \mathbb{1})\} . $$
$\mathbb{1}$ 条件が 3 回発生します。
:::

::: solution exr:fnam-other-name
最初のエントリが常にカウントされるため、名前 $\{(\emptyset, \mathbb{1}), (\emptyset, p)\}$ の値は $\{0\}$ になります。エントリが 2 つあるため、$\check{1}$ ではありません。 $\{\mathbb{1}, a, b\}$ の場合、両方の汎用フィルターの名前 $\{(\emptyset, a), (\emptyset, b)\}$ の値は $\{0\}$ になります。汎用ではないフィルター $\{\mathbb{1}\}$ の場合、その値は $\emptyset$ です。
:::

::: solution exr:fnam-old-membership
$G$ を任意の汎用フィルターとします。 @lem:fnam-check、$\check{x}_G = x$、$\check{y}_G = y$ による。 $x \in y$ の場合、各 $G$ の $M[G]$ では $\check{x} \in \check{y}$ が true になります。すべての汎用フィルターには $\mathbb{1}$ が含まれるため、$\mathbb{1} \Vdash \check{x} \in \check{y}$ になります。 $x \notin y$ の場合、各 $M[G]$ で $\check{x} \notin \check{y}$ が true になるため、$\mathbb{1}$ はそれを強制法します。
:::

::: solution exr:fnam-dense-decision
$D$ は、$\{p : p \Vdash \varphi\}$ と $\{p : p \Vdash \neg \varphi\}$ の結合です。 @thm:fnam-definability では、両方のセットが $M$ にあり、$D$ も同様です。この定理が必要になるのはここだけです。

$D$ は @lem:fnam-forces-rules のパート 1 によってオープンされます。密度については $p \in \mathbb{P}$ とし、$p \in G$ を備えた汎用フィルター $G$ を使用します。 $M[G]$ では、$\varphi$ と $\neg \varphi$ のいずれかが true になります。 @thm:fnam-truth によって、一部の $q \in G$ はこのステートメントを強制法します。 $p$ と $q$ の共通の拡張子は $D$ にあります。
:::

::: solution exr:fnam-or
1. $p \in G$ と $p \Vdash \varphi$ の場合、$M[G]$ では $\varphi$ が true になり、$\varphi \vee \psi$ も同様になります。 $\psi$も同様です。
2. $\{\mathbb{1}, a, b\}$、条件 $\mathbb{1}$、名前 $\tau = \{(\emptyset, a)\}$ を考えてみましょう。 $\varphi$ を $\tau = \check{0}$ とし、$\psi$ を $\tau = \check{1}$ とします。各汎用フィルターについて、そのうちの 1 つが true になるため、$\mathbb{1} \Vdash \varphi \vee \psi$ になります。ただし、$\mathbb{1}$ は、$G_a$ のため、$\varphi$ を強制法しません。また、$G_b$ のため、$\psi$ を強制法しません。
3. $p \Vdash \varphi \vee \psi$ にしましょう。 @cor:fnam-rules のルール 3 により、一部の $q \le p$ は 2 つのうち 1 つを強制法します (たとえば、$\varphi$)。 $r \le p$にしましょう。この場合、$r$ と $q$ は互換性があり、共通の拡張子により $\varphi$ が強制法されます。したがって、ルール 1 により、$\{s \le p : s \Vdash \varphi\}$ は $p$ および $p \Vdash \varphi$ よりも密です。
:::

::: solution exr:fnam-union
1. $\tau = \{(\{(\emptyset, a)\}, \mathbb{1})\}$ にしましょう。証明内の名前は $\{(\emptyset, \mathbb{1})\}$ で、値は $\{\emptyset\}$ です。ただし、$\tau_{G_b} = \{\emptyset\}$と$\bigcup \tau_{G_b} = \emptyset$。
2. $(\rho, p) \in \nu$ を $p \in G$ とし、定義どおり $(\sigma, r)$ と $(\rho, s)$ を取ります。次に、$G$ が上向きに閉じているため、$r, s \in G$ になります。つまり、$\rho_G \in \sigma_G \in \tau_G$、および$\nu_G \subseteq \bigcup \tau_G$です。逆に$y \in x \in \tau_G$とします。次に、$x = \sigma_G$ と $(\sigma, r) \in \tau$ および $r \in G$、および $y = \rho_G$ と $(\rho, s) \in \sigma$ および $s \in G$ です。 $p \in G$ を $r$ と $s$ の共通拡張子とします。続いて$(\rho, p) \in \nu$、$y \in \nu_G$。

パート 1 の例では、$r = \mathbb{1}$ と $s = a$ があります。 $p = r = s$ の場合、名前 $\nu$ は空になりますが、$\bigcup \tau_{G_a} = \{\emptyset\}$ になります。 2 つの条件は異なっていてもよく、1 つの条件が両方を表す必要があります。
:::

::: solution exr:fnam-ordinals
1. 私たちは誘導を使用します。 $\tau_G$ の各要素は、$\sigma_G$ と $\sigma \in \operatorname{dom}(\tau)$ です。帰納仮説 $\operatorname{rank}(\sigma_G) \le \operatorname{level}(\sigma) < \alpha$ による。 $\tau_G$ のランクは、その要素のランクより大きい最小順序であるため、最大でも $\alpha$ です。
2. 名前 $\check{\alpha}$ のレベルは $\alpha$ です。そのドメインは $\{\check{\beta} : \beta < \alpha\}$ で、帰納的にこれらの名前のレベルは $\beta < \alpha$ です。 $\beta$ を $M[G]$ の順序数 ($\beta = \tau_G$) とします。レベルは絶対概念からの再帰によって定義されるため、$\operatorname{level}(\tau) \in M$ になります。パート 1、$\beta = \operatorname{rank}(\beta) \le \operatorname{level}(\tau)$、$\beta \in M$ による。したがって、$M[G]$ の順序数は $M$ の順序数です。それぞれは最初の文によるレベルであり、$M^{\mathbb{P}}$ の名前の各レベルは $M$ の順序数です。
3. ランクは絶対なので$V_\alpha^M = V_\alpha \cap M \subseteq V_\alpha \cap M[G] = V_\alpha^{M[G]}$。 $\alpha \le \omega$ の場合、すべての推移モデルには遺伝的に有限な集合が含まれるため、両方の集合は $V_\alpha$ になります。 $\alpha > \omega$ の場合、ポーズセット $\operatorname{Fn}(\omega, 2)$ は、$V_{\omega + 1} \subseteq V_\alpha$ の新しいセット $c \subseteq \omega$ を与えます。したがって、$\alpha \le \omega$ の場合は、すべてのポーズセットが平等になります。
:::

::: solution exr:fnam-old-filter
1. @thm:fnam-extension のパート 4 を $N = M$ と組み合わせて使用します。 $M \subseteq N$ と $G \in N$ による ZF の推移モデルですので、$M[G] \subseteq M$ になります。定理のパート 1 により、$M \subseteq M[G]$ が得られます。
2. $M[G] = M$の場合は$G \in M[G] = M$。逆はパート1です。
3. そんな人には@prop:fpos-not-in-modelのポーズセット$G \notin M$。というわけでパート2の$M[G] \ne M$。
:::

::: solution exr:fnam-function
しましょう
$$ \dot{f} = \{(\operatorname{op}(\check{x}, \check{y}), q) : q \in C,\ x \in A,\ y = f_q(x)\} . $$
ファミリは $M$ にあるため、$\dot{f} \in M$ になります。フィルター $G$ は、1 つの条件 $q$ (@prop:fpos-equivalent) で最大アンチチェーン $C$ を満たします。重要なエントリは、この $q$ を持つエントリです。したがって、値は $\{(x, f_q(x)) : x \in A\} = f_q$ です。

2 番目のケースでは、
$$ \dot{f} = \{(\operatorname{op}(\check{x}, \check{y}), q) : x \in A,\ q \in C_x,\ y = y_{x, q}\} . $$
各 $x$ には、$q \in C_x \cap G$ が 1 つだけ存在します。したがって、$\dot{f}_G$ は、この $q$ の $x$ を $y_{x, q}$ に送信する $A$ の関数です。値は $M$ である必要はありません。値 $0$ および $1$ を持つ $\operatorname{Fn}(\omega, 2)$、$A = \omega$、および $C_n = \{\{(n, 0)\}, \{(n, 1)\}\}$ の場合、名前は $\dot{g}$ で、その値 $g$ は $M$ にはありません。最初のケースでは、1 つの条件が関数全体を決定するため、値は常に $M$ になります。
:::

::: solution exr:fnam-count-nice
1. $\omega$ のサブセットの適切な名前は、アンチチェーンのシーケンス $(C_n)_{n \in \omega}$ によって与えられます。各アンチチェーンは、$\mathbb{P}$ の可算サブセットです。空でない各サブセットは $\omega$ から $\mathbb{P}$ までの関数の範囲であるため、可算サブセットは最大で $\lambda^{\aleph_0}$ 個です。したがって、素敵な名前はせいぜい $(\lambda^{\aleph_0})^{\aleph_0} = \lambda^{\aleph_0 \cdot \aleph_0} = \lambda^{\aleph_0}$ 個です。
2. ここで、長さ $\kappa$ のシーケンスが必要になります。最大でも $(\lambda^{\aleph_0})^\kappa = \lambda^{\aleph_0 \cdot \kappa} = \lambda^\kappa$ 個です。
3. アンチチェーンは $\mathbb{P}$ のサブセットであるため、最大で $2^\lambda$ アンチチェーンが存在します。したがって、素敵な名前はせいぜい $(2^\lambda)^{\aleph_0} = 2^{\lambda \cdot \aleph_0} = 2^\lambda$ 個です。
:::

::: solution exr:fnam-trivial-poset
1. フィルタは $\{\mathbb{1}\}$ のみです。唯一の密集合 $\{\mathbb{1}\}$ を満たすため、汎用です。 @exr:fnam-old-filter の $M$ および $M[G] = M$ にあります。この場合、$\mathbb{1} \Vdash \varphi(\tau)$ は、$M$ で $\varphi(\tau_G)$ が真であることを意味します。
2. $G = \{\mathbb{1}\}$ を $x = \tau_G$ とします。次に、唯一の汎用フィルターとして $x \in M$、および $\tau_G = \check{x}_G$ を使用します。ということで$\mathbb{1} \Vdash \tau = \check{x}$。 $y \ne x$ の場合、$\check{y}$ と $\tau$ の値は異なります。
3. 任意の 2 つの条件には共通の拡張子があるため、セット全体 $\mathbb{P}$ はフィルターです。 $G$ を汎用とします。次に、$G \subseteq \mathbb{P}$ と $G$ は汎用なので、@prop:fpos-dense-below のパート 3 による $G = \mathbb{P}$ になります。つまり、$G \in M$と$M[G] = M$です。汎用フィルターは 1 つだけです。ステートメントは拡張部分で true または false になり、$\mathbb{1}$ はそれまたはその否定を強制法します。
:::

::: solution exr:fnam-minimal
1. @thm:fnam-extension、$M[G] \subseteq N$ のパート 4 による。仮説 $N \subseteq M[G]$ を使用すると、$N = M[G]$ が得られます。 $N$ では、値の再帰に解があり、この解が絶対であることを証明する公理 (@thm:absm-recursion) が必要です。これらは、べき集合公理を持たない ZF の有限多公理です。
2. $N$ において、$g$ を $c$ の特性関数とし、$G' = \{p \in \mathbb{P} : p \subseteq g\}$ とします。このセットは$\mathbb{P} \in M \subseteq N$から分離して$N$になっています。 @prop:fpos-generic-function のパート 1 により、$G' = G$ が得られます。つまり、$G \in N$と$M[G] \subseteq N$です。したがって、$M[G]$ は、$M$ と $c$ を含む ZF の最も推移性の低いモデルです。
3. $b \in M$を$b \subseteq \omega$にしましょう。セット
$$ D_b = \{p \in \mathbb{P} : \text{there is an } n \text{ with } 2n \in \operatorname{dom}(p) \text{ and } (p(2n) = 1 \iff n \notin b)\} $$
$M$にあります。各条件で偶数の $2n$ がいくつか空いているため、密度が高くなります。したがって、$G$ には $p \in D_b$ および $c_0 \ne b$ が含まれます。これはすべての $b \in M$ に当てはまり、したがって $c_0 \notin M$ になります。
:::

::: solution exr:fnam-well-order
1. 各 $x \in \tau_G$ は、一部の $\xi < \alpha$ では $(\sigma_\xi)_G$ であるため、$\xi(x)$ が存在します。 $\xi(x) = \xi(y)$の場合は$x = (\sigma_{\xi(x)})_G = y$。したがって、$x \mapsto \xi(x)$ は、$\tau_G$ から $\alpha$ への 1 対 1 マップです。順序 $\prec$ は順序数の順序からコピーされているため、適切な順序です。
2. $\dot{f} = \{(\operatorname{op}(\check{\xi}, \sigma_\xi), \mathbb{1}) : \xi < \alpha\}$ を関数 $\xi \mapsto (\sigma_\xi)_G$ の名前とします。 $\psi(\xi, f, t)$ を「すべての $\zeta < \xi$ に対する $f(\xi) \in t$ および $f(\zeta) \ne f(\xi)$」という式とします。 $M[G]$ では、$x = f(\xi)$ の $\xi = \xi(x)$ という値について述べています。しましょう
$$ \dot{R} = \{(\operatorname{op}(\sigma_\xi, \sigma_\eta), p) : \xi < \eta < \alpha,\ p \in \mathbb{P},\ p \Vdash \psi(\check{\xi}, \dot{f}, \tau) \wedge \psi(\check{\eta}, \dot{f}, \tau)\} . $$
この名前は、@thm:fnam-definability による $M$ にあります。 $p \in G$ のエントリがカウントされる場合は、$x = (\sigma_\xi)_G$ と $y = (\sigma_\eta)_G$、および $x \prec y$ の場合は $\xi = \xi(x)$ と $\eta = \xi(y)$ になります。逆に、$x \prec y$、$\xi = \xi(x)$、$\eta = \xi(y)$とします。 $M[G]$ では 2 つのステートメントが当てはまります。 @thm:fnam-truth によって、一部の $p \in G$ は両方を強制法するため、$(x, y)$ のペアは $\dot{R}_G$ になります。

$\psi$ は、$\zeta < \xi$ に量化子を含む 1 つのステートメントであることに注意してください。各 $\zeta$ に個別に $\sigma_\zeta \ne \sigma_\xi$ を強制法する条件を要求した場合、$G$ で無限に多くの条件が得られ、共通の拡張子を持つ必要はありません。
3. 強制法定理は、$M$ ではその証明に選択肢がないため、ZF のモデルにも当てはまります。したがって、パート 1 と 2 は、$\tau_G$ が $M[G]$ 内で適切な順序であることを示しています。 $M[G]$ で選択が失敗した場合、一部の名前のドメインは $M$ で順序が正しくありません。
:::

::: solution exr:fnam-maximum-choice
$I = \emptyset$ の場合、空の関数は選択関数であるため、パート 3 には $I \ne \emptyset$ の場合のみが必要です。各 $i \in I$ は $\mathbb{P}$ では最小限であるため、$q = i$ の場合のみ $q \le i$ になります。 $G_i = \{\mathbb{1}, i\}$と書きます。最初にすべての名前を表示します。
$$ i \Vdash^* \sigma = \rho \iff \sigma_{G_i} = \rho_{G_i} , \qquad i \Vdash^* \pi \in \rho \iff \pi_{G_i} \in \rho_{G_i} . $$
$i$ の下には $i$ のみがあります。したがって、条項 2 では、$r \in G_i$ および $i \Vdash^* \pi = \sigma$ を含むエントリ $(\sigma, r) \in \rho$ がある場合に限り、$i \Vdash^* \pi \in \rho$ となります。 $(\pi, \sigma)$ の最初のクレームでは、$\pi_{G_i} \in \rho_{G_i}$ となります。第 1 条では、2 つのドメイン内のすべての $\pi$ について、$\pi_{G_i} \in \rho_{G_i}$ の場合に限り、$\pi_{G_i} \in \sigma_{G_i}$ であると述べています。 $\sigma_{G_i} = \rho_{G_i}$です。したがって、両方の主張の後に、@eq:fnam-levels のようなレベルでの帰納法が続きます。

1. @lem:fnam-star-derived のパート 3 までに、ある名前 $\nu$ に対して $q$ と $q \Vdash^* \nu \in \tau$ という高密度の条件セットが必要になります。 $I$のセットは密度が濃いです。 $i \in I$ の場合は $x \in X_i$ があり、$(\check{x}, i) \in \tau$ の場合は $i \Vdash^* \check{x} \in \tau$ になります。すべての $i$ に対して $x$ を選択する必要はありません。「名前がある」だけで十分です。
2. $i \Vdash^* \pi \in \tau$があるので、$\pi_{G_i} \in \tau_{G_i} = X_i$です。 $x = \pi_{G_i}$にしましょう。次に、$\check{x}_{G_i} = x$から$i \Vdash^* \pi = \check{x}$です。 $y \ne x$ の場合、この主張は $i \Vdash^* \pi = \check{y}$ が false であることを示します。
3. この $\mathbb{P}$ と公式 $x \in y$ の最大原理により、パート 2 のように $\pi$ という名前が付けられます。関数 $i \mapsto \pi_{G_i}$ は、追加の選択肢のない 1 つのセット $\pi$ と $\pi_{G_i} \in X_i$ によって定義されます。したがって、素な空でない集合の各族には選択関数があります。空ではないセットのファミリー $(Y_i)_{i \in I}$ については、素セット $\{i\} \times Y_i$ を使用します。これが選択の公理であり、基本理論は ZF です。この原則を 1 つの式にのみ使用しました。
:::

::: solution exr:fnam-delta-zero
量化子が制限されている場合、数式は $\Delta_0$ になります。量化子は、セット内のペア、ペアの部分、またはセットとして指定された関数の定義域にわたって実行できます。その後、@prop:absm-basic-notions のように、有界の量化子を使用して記述することができます。コメントなしでこれを使用します。

1. 「$T$ は名前の推移的なセットです」と記述されています。各 $\tau \in T$ の各要素は、$(\sigma, p)$ と $\sigma \in T$ および $p \in \mathbb{P}$ のペアです。 $T$と$\mathbb{P}$の$\Delta_0$です。 $\in$ に沿った帰納法により、そのような $T$ のすべての要素は名前になります。 $\pi, \tau \in T$ と $T \times T$ 上の関数 $h$ の場合、$m_h(p, \pi, \tau)$ を式とします。
$$ \forall s \le p\ \exists q \le s\ \exists (\rho, r) \in \tau\ \bigl( q \le r \wedge q \in h(\pi, \rho) \bigr) . $$
これは @def:fnam-star の第 2 条で、質問 $\pi = \rho$ の代わりに $h$ が使用されます。テーブルの条件は次のとおりです。すべての $\sigma, \tau \in T$ および $p \in \mathbb{P}$ に対して、次の場合にのみ $p \in h(\sigma, \tau)$ があります。
$$ \forall \pi \in \operatorname{dom}(\sigma) \cup \operatorname{dom}(\tau)\ \forall q \le p\ \bigl( m_h(q, \pi, \sigma) \leftrightarrow m_h(q, \pi, \tau) \bigr) , $$
そして$h(\sigma, \tau) \subseteq \mathbb{P}$。すべての量化子は、$\mathbb{P}$ および $T$ の要素、および $T$ の名前のエントリに対して実行されます。つまり、これは $\Delta_0$ の式になります。関数 $h(\sigma, \tau) = \{p : p \Vdash^* \sigma = \tau\}$ はそれを満たします。 $h$ と $h'$ がそれを満たす場合、レベルの最大値での帰納法により、それらは等しいことになります。右側は、最大値が小さいペア (@eq:fnam-levels) での $h$ の値のみを要求します。

2. 数式のコードをタプルとします。 $x = y$ の場合は $(0, x, y)$、$x \in y$ の場合は $(1, x, y)$、否定の場合は $(2, c)$、接続詞の場合は $(3, c, d)$ です。コード $c$ の式では $\forall x \in y$ の $(4, x, y, c)$ です。ここで、$x \ne y$ です。変数は自然数です。 $C$ を、各コードに含まれるコードを含むコードのセットとする。 $v$ を発生する変数のセットとする。 $A$ を $v$ から $T$ までの空でない関数のセットとする。 $s \in A$、$x \in v$、および $\sigma \in T$ の場合、$s[x \mapsto \sigma]$ を、$x$ の値 $\sigma$ と $s$ の他の値を持つ関数とします。 $A$にはこれらの機能がすべて含まれていることをお願いします。これらの条件はすべて $\Delta_0$ です。数式のテーブルは、$\mathbb{P}$ のサブセットである値を持つ $C \times A$ 上の関数 $k$ で、すべての $s \in A$ および $p \in \mathbb{P}$ に対して次のようになります。

- $k((0, x, y), s) = h(s(x), s(y))$;
- $m_h(p, s(x), s(y))$ の場合に限り、$p \in k((1, x, y), s)$。
- $k(c, s)$ に $q \le p$ がない場合に限り、$p \in k((2, c), s)$。
- $k((3, c, d), s) = k(c, s) \cap k(d, s)$;
- 各エントリ $(\sigma, r) \in s(y)$ および $q \le p$ および $q \le r$ を含む各 $q$ の $q \in k(c, s[x \mapsto \sigma])$ の場合に限り、$p \in k((4, x, y, c), s)$。

最後の句 $\sigma \in T$ では、$T$ は推移的であるためです。つまり、$s[x \mapsto \sigma] \in A$。これも、$k$、$h$、$C$、$v$、$A$、$T$、$\mathbb{P}$ の $\Delta_0$ 条件です。コードの帰納法により、そのような $k$ は 1 つだけ存在します。大きい $T$ または $A$ は、同じ帰納法により、共通の引数で同じ値を与えます。

3. $\Theta$ を $\Delta_0$ 条件の論理積とします。$T$ は名前の推移的なセット、$h$ は $T$ のテーブル、$C, v, A, k$ はパート 2 と同様で、$c \in C$ となります。 $\Theta$ も $t \in A$、$x \in v \cap \operatorname{dom}(s)$ については $t(x) = s(x)$、他のすべての $x \in v$ については $t(x) = \emptyset$ とします。 ZFC は、そのようなセットがすべての $c$ および $s$ に存在することを証明します。 $T$ と $\emptyset$ の名前、$s$ の名前、ドメインの名前などを考えてみましょう。 $A$ を $v$ から $T$ までのすべての関数のセットとします。 $p \in k(c, t)$ が成り立つかどうかは、選択には依存しません。したがって、$F$ はそれぞれと同等です。
$$ \exists T, h, C, v, A, k, t\ \bigl( \Theta \wedge p \in k(c, t) \bigr) \qquad \text{and} \qquad \forall T, h, C, v, A, k, t\ \bigl( \Theta \to p \in k(c, t) \bigr) . $$
1 つ目は $\Sigma_1$、2 つ目は $\Pi_1$ です。 @cor:absm-sigma-one により、関係は ZFC の推移モデルに対して絶対的になります。

4. $\varphi$ の帰納法により、@cor:fnam-rules と @prop:fnam-bounded を使用すると、関係 $p \Vdash_{M, \mathbb{P}} \varphi(\bar{\tau})$ は $M$ の表の条項を満たします。つまり、$M$で読むと$F$になります。パート 3 では、これは $\mathbf{V}$ で読み取られた $F$ と同じですが、$M$ については言及されていません。

5. 無制限の量化子の場合、最後の句は「for all names $\sigma$」になります。その場合、$T$ にはすべての名前が含まれる必要があります。これは適切なクラスであり、どのテーブルもセットではありません。固定数の無制限の量化子ごとに、これらの量化子を先頭に持つ式を書くことができます。セクション 5.5 のポーズセット $\{\mathbb{1}\}$ の議論により、すべてに対応する 1 つの公式は不可能です。
:::

::: solution exr:fnam-behaviours
1. このような名前のドメインは最大 $1$ レベルの 8 つの名前の集合であり、条件は 3 つあります。したがって、$8 \cdot 3 = 24$ 個のエントリと $2^{24} = 16\,777\,216$ 個の名前が存在します。
2. 各値は、$\emptyset$、$\{0\}$、$\{1\}$、$\{0, 1\}$ の 4 つのセットのいずれかです。したがって、最大で $4 \cdot 4 = 16$ ペアが発生する可能性があります。プログラムは 24 個のエントリを順番に追加します。値のペアごとに、その値を持つ名前の数を示すテーブルが保持されます。エントリ $e$ は、ペア $(u, v)$ を $(u \cup \{e\}_{G_a}, v \cup \{e\}_{G_b})$ に送信します。ここで、$\{e\}$ は、このエントリのみを持つ名前です。したがって、$k + 1$ エントリのテーブルは、16 ステップの $k$ エントリのテーブルに従います。 16 ペアすべてが発生します。 `examples/F9/names` のテスト `TestBehavioursLevelTwo` がこれを行います。
3. 1 つの名前には値 $(\emptyset, \emptyset)$ (空の名前) があります。各エントリには条件 $\mathbb{1}$、$a$、または $b$ があるため、少なくとも 1 つのフィルターでカウントされます。また、$14\,804\,377$ 名には $(2, 2)$ という値が含まれます。これは全名前の約 88% です。
:::

::: solution exr:fnam-lean
```lean
import Mathlib.SetTheory.ZFC.Basic

inductive Name (P : Type) : Type 1
  | mk (ι : Type) (name : ι → Name P) (cond : ι → P) : Name P

noncomputable def Name.value {P : Type} (G : Set P) : Name P → ZFSet.{0}
  | mk ι name cond => ZFSet.range fun i : {i : ι // cond i ∈ G} => (name i.1).value G

inductive Cond
  | one | a | b

def none' : Name Cond := ⟨Empty, Empty.elim, Empty.elim⟩

def nm (s : Set Cond) : Name Cond := ⟨s, fun _ => none', fun i => i⟩

theorem value_none (G : Set Cond) : none'.value G = ∅ := by
  ext x
  simp [none', Name.value]

theorem value_nm (s G : Set Cond) (h : (s ∩ G).Nonempty) : (nm s).value G = {∅} := by
  obtain ⟨p, hs, hG⟩ := h
  ext x
  simp only [nm, Name.value, ZFSet.mem_range, ZFSet.mem_singleton, value_none]
  exact ⟨fun ⟨_, hi⟩ => hi.symm, fun hx => ⟨⟨⟨p, hs⟩, hG⟩, hx.symm⟩⟩

theorem value_nm_empty (s G : Set Cond) (h : s ∩ G = ∅) : (nm s).value G = ∅ := by
  ext x
  simp only [nm, Name.value, ZFSet.mem_range, ZFSet.notMem_empty, iff_false]
  rintro ⟨⟨⟨p, hs⟩, hG⟩, -⟩
  exact (h ▸ ⟨hs, hG⟩ : p ∈ (∅ : Set Cond))

example : (nm {.a}).value {.one, .a} = {∅} := value_nm _ _ ⟨.a, by simp⟩

example : (nm {.a}).value {.one, .b} = ∅ := value_nm_empty _ _ (by ext x; cases x <;> simp)

example : (nm {.a, .b}).value {.one, .b} = {∅} := value_nm _ _ ⟨.b, by simp⟩
```

名前は、各インデックスの条件を持つ名前のファミリーです。名前の値は、条件が $G$ にあるメンバーの値のセットです。各メンバーがより小さい名前であるため、Leanは再帰を受け入れます。 `none'` は空の名前で、`nm s` は $p \in s$ のエントリ $(\emptyset, p)$ を含む名前です。 2 つの補題はその値を示し、3 つの例はセクション 5.1 の表の行です。ファミリの 2 つのメンバーが同じ条件で同じ名前になる可能性があるため、このタイプにはペアのセットよりも多くのメンバーが含まれます。値については、これに違いはありません。
:::
