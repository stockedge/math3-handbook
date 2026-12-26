---
title: ブール値を含む公理
---

$\sigma$ と $\tau$ を @ex:fpax-membership の名前とします。 $x \in \tau$と$x \ne \sigma$のすべてのセットは何ですか? $a$の世界では$\{\emptyset\}$、$b$の世界では$\{1\}$となります。 1 つの名前が両方のセットを表す必要があります。 $\tau$ の各エントリを保持し、その値を小さくします。エントリ $(\emptyset, 1)$ は値 $1 \wedge \lVert \emptyset \ne \sigma \rVert = a$ を取得し、$(\check{1}, b)$ は $b \wedge \lVert \check{1} \ne \sigma \rVert = b \wedge b = b$ を取得します。名前は $\{(\emptyset, a), (\check{1}, b)\}$ で、どちらの世界にも当てはまります。このような名前を使用して、このセクションでは、ZFC の各公理が値 $1$ を持つことを示します。まず、$1$ という値がどのような用途に適しているかを示します。

## 導出により値が保持される

::: theorem thm:fpax-boolean-soundness (ブール値による健全性)
$\Gamma$ を一連の式とし、セクション 12.3 の規則に従って $\Gamma \vdash \varphi$ とします。各自由変数の場所に $\mathbb{B}$ 名を入力します。 $z \in \mathbb{B}$ が各 $\psi \in \Gamma$ の $z \le \lVert \psi \rVert$ を満たす場合は、$z \le \lVert \varphi \rVert$ になります。特に、各 $\psi \in \Gamma$ の値が $1$ である場合、$\varphi$ の値は $1$ になります。
:::

::: proof
すべての $z$ と名前のすべての選択肢に対して、ルールごとに 1 つのケースを使用して、導出に帰納法を使用します。

*ax.* 式 $\varphi$ は $\Gamma$ にあります。

*impI.* 要素 $z \wedge \lVert \varphi \rVert$ は、$\Gamma, \varphi$ のすべての式の値を下回っているため、$\lVert \psi \rVert$ を下回っています。ここでは @eq:fpax-implies を使用します。

*impE.* $z \le (\lVert \varphi \rVert \Rightarrow \lVert \psi \rVert)$ と $z \le \lVert \varphi \rVert$ から $z = z \wedge \lVert \varphi \rVert \le \lVert \psi \rVert$ が得られます。

*raa.* 要素 $z \wedge \neg \lVert \varphi \rVert$ は、$\Gamma, \neg \varphi$ のすべての式の値を下回っています。つまり$\lVert \bot \rVert = 0$以下になります。したがって、$z \le \lVert \varphi \rVert$。

*allI.* $\tau$ を任意の名前にし、それを新しい変数 $x$ の場所に置きます。 $\Gamma$ の式には $x$ が含まれていないため、値は変わりません。仮説により $z \le \lVert \varphi(\tau) \rVert$ が得られます。したがって、$z$ は $\tau$ 全体よりも下にあります。

*allE.* $\lVert \forall x\, \varphi(x) \rVert$ は $\lVert \varphi(\tau) \rVert$ の下にあります。ここで、$\tau$ は変数 $y$ の名前です。

*eqI.* これは @prop:fpax-bvm-equality のパート 1 です。

*eqE.* $\sigma$ と $\tau$ を $x$ と $y$ の名前とします。次に、命題のパート 6 による $z \le \lVert \sigma = \tau \rVert \wedge \lVert \varphi(\sigma) \rVert \le \lVert \varphi(\tau) \rVert$。
:::

証明には平等の法則のみが使用され、名前のプロパティは使用されません。 @chk:fpax-syntax への回答に含まれる解決策のLean テキストには、同じ 8 つのケースを含む、この一般的な形式の定理があります。

ZFC では、名前はクラスを形成し、単一関数 $\varphi \mapsto \lVert \varphi \rVert$ はありません。したがって、定理はスキーマです。書き留めた導出ごとに、ZFC がその主張を証明します。タイプ理論では、名前は次の宇宙の *タイプ* を形成し、すべての公式には 1 つの定理があります。

::: corollary cor:fpax-independence (ブール値による独立性)
$\varphi$ を集合論の文とする。 ZFC が、$\mathbf{V}^{\mathbb{B}}$ 内に $\lVert \varphi \rVert \ne 1$ を含む完全なブール代数 $\mathbb{B}$ が存在することを証明するとします。 ZFC が一貫している場合、ZFC は $\varphi$ を証明しません。
:::

::: proof
ZFC から $\varphi$ の導出があるとします。有限個の公理を使用します。 ZFCで議論する。仮説によれば、$\mathbb{B}$ と $\lVert \varphi \rVert \ne 1$ が存在します。以下の @thm:fpax-bvm-zfc により、有限個の公理のそれぞれは値 $1$ を持ちます。 @thm:fpax-boolean-soundness、$\lVert \varphi \rVert = 1$ による。したがって、ZFC は矛盾を証明します。
:::

@thm:fnam-consistency では、公理の有限リストが可算推移モデル $M$ を取得し、リフレクション、コラプス、および汎用フィルターが必要です。ここでは、ZFC の有限部分のモデルさえも発生しません。その代償として、その発言はもはや「真実」ではなくなるのです。それだけの価値があるのです。

## 名前を確認する

セット $x$ の場合は $\check{x} = \{(\check{y}, 1) : y \in x\}$ とします。これらの名前により、$\mathbf{V}$ のセットが $\mathbf{V}^{\mathbb{B}}$ に組み込まれます。

::: lemma lem:fpax-check (チェック名の値)
$\varphi(x_1, \dots, x_n)$ を $\Delta_0$ 式とし、$x_1, \dots, x_n$ を集合とします。 $\varphi(x_1, \dots, x_n)$ が true の場合、$\lVert \varphi(\check{x}_1, \dots, \check{x}_n) \rVert = 1$ になります。 false の場合、値は $0$ です。
:::

::: proof
$x = y$ の場合、より大きなランクで誘導を使用します。 $z \in x$にしましょう。 $\check{z} \in \check{y}$ の値は、$\lVert \check{z} = \check{w} \rVert$ と $w \in y$ を結合したものです。仮説によれば、これらは $0$ または $1$ であり、正確には $w = z$ の場合は $1$ です。したがって、$\check{x} \subseteq \check{y}$ の値は、$x \subseteq y$ の場合は $1$、それ以外の場合は $0$ になります。これにより、$x = y$ のクレームが得られ、次に $x \in y$ のクレームが得られます。要素 $0$ および $1$ は $\Rightarrow$ の下で閉じられており、量化子 $\forall u \in \check{x}$ は、@lem:fpax-bounded によって、名前 $\check{u}$ と $u \in x$ を組み合わせたものです。
:::

## 各公理の値は 1 です

::: theorem thm:fpax-bvm-zfc (ブール値モデルの ZFC)
ZFC の各公理 $\varphi$ について、ZFC は以下を証明します。 $\mathbf{V}^{\mathbb{B}}$ の $\lVert \varphi \rVert = 1$、$0 \ne 1$ を含む完全なブール代数 $\mathbb{B}$ ごとに。
:::

これはスキーマであり、公理ごとに 1 つの定理があります。 「$\psi(x)$ を持つ $x$ がある」ことを示すには、値 $1$ があり、$\lVert \psi(\rho) \rVert = 1$ を持つ 1 つの名前 $\rho$ を見つけるだけで十分です。 「$\varphi$ の場合、$\psi$」の場合は、$\lVert \varphi \rVert \le \lVert \psi \rVert$ を表示します。 @thm:fpax-boolean-soundness によって、これまでに示したものの論理的帰結を使用できます。最初の読み取り時に、分離、電源の設定、および交換が行われます。

::: proof
*拡張性* 名前を $\sigma, \tau$ とし、$c = \lVert \forall x\, (x \in \sigma \leftrightarrow x \in \tau) \rVert$ とします。 $(\pi, a) \in \sigma$の場合は$c \wedge a \le c \wedge \lVert \pi \in \sigma \rVert \le \lVert \pi \in \tau \rVert$があります。つまり、$c \le \lVert \sigma \subseteq \tau \rVert$、そして同様に$c \le \lVert \tau \subseteq \sigma \rVert$です。したがって、$c \le \lVert \sigma = \tau \rVert$。

*ペアリング* $\rho = \{(\sigma, 1), (\tau, 1)\}$にしてください。次に、それぞれの名前が $\xi$ の $\lVert \xi \in \rho \rVert = \lVert \xi = \sigma \rVert \vee \lVert \xi = \tau \rVert$ になります。

*分離。* $\sigma$ を名前、$\varphi(x)$ を数式とし、おそらく名前が含まれるようにします。しましょう
$$ \rho = \{(\pi, a \wedge \lVert \varphi(\pi) \rVert) : (\pi, a) \in \sigma\} . $$ {#eq:fpax-分離}
$\mathbf{V}$の交換によるセットです。それぞれの名前 $\xi$ について、@prop:fpax-bvm-equality のパート 6 は $\lVert \xi = \pi \rVert \wedge \lVert \varphi(\pi) \rVert = \lVert \xi = \pi \rVert \wedge \lVert \varphi(\xi) \rVert$ を与えます。したがって、公理が示すように、$\lVert \xi \in \rho \rVert$ は $a \wedge \lVert \xi = \pi \rVert \wedge \lVert \varphi(\xi) \rVert$ の結合であり、これは $\lVert \xi \in \sigma \rVert \wedge \lVert \varphi(\xi) \rVert$ になります。

*ユニオン* 名前は$\{(\rho, a \wedge b) : (\pi, a) \in \sigma,\ (\rho, b) \in \pi\}$です。計算は@exr:fpax-unionとなります。

*冪集合* 名前を$\sigma$とし、$D = \operatorname{dom}(\sigma)$とします。考え方: $\sigma$ のサブセットの場合、各 $\pi \in D$ がどの値で含まれているかを知るだけで十分です。各関数 $\chi: D \to \mathbb{B}$ はそれ自体が名前であり、ペア $(\pi, \chi(\pi))$ のセットです。 $\Pi$ を、これらすべての $\chi$ に対するペア $(\chi, 1)$ のセットとする。名前 $\tau$ を $\chi_\tau(\pi) = \lVert \pi \in \tau \rVert$ にします。 $c = \lVert \tau \subseteq \sigma \rVert$ は $\lVert \tau = \chi_\tau \rVert$ を下回っていると主張します。エントリの選択により、$\lVert \chi_\tau \subseteq \tau \rVert = 1$。他の方向の場合は $(\xi, b) \in \tau$ にします。この場合、$c \wedge b$ は $\xi \in \sigma$ および $\xi \in \tau$ の値を下回ります。したがって、それは以下です
$$ \bigvee_{\pi \in D} \lVert \xi = \pi \rVert \wedge \lVert \xi \in \tau \rVert \le \bigvee_{\pi \in D} \lVert \xi = \pi \rVert \wedge \lVert \pi \in \tau \rVert = \lVert \xi \in \chi_\tau \rVert . $$
したがって、$c \le \lVert \tau \subseteq \chi_\tau \rVert$、そしてその主張は成り立ちます。 $(\chi_\tau, 1) \in \Pi$ なので、$\lVert \tau \subseteq \sigma \rVert \le \lVert \tau \in \Pi \rVert$ になります。したがって、$\Pi$ には、値 $1$ を持つ $\sigma$ のすべてのサブセットが含まれており、分離すると正確にサブセットのセットが得られます。

*Infinity.* 「集合 $x$ は帰納的です」 (@def:zfc-inductive) は、有界数量詞を使用してのみ記述できます。 @lem:fpax-check により、$\check{\omega}$ は値 $1$ で帰納的になります。

*交換品。* もっと見る名前 $\sigma$ と式 $\varphi(x, y)$ には、名前 $\kappa$ があります。
$$ \lVert \forall x \in \sigma\, \bigl( \exists y\, \varphi(x, y) \to \exists y \in \kappa\ \varphi(x, y) \bigr) \rVert = 1 . $$
$\pi \in \operatorname{dom}(\sigma)$ にしましょう。すべての名前 $\tau$ の値 $\lVert \varphi(\pi, \tau) \rVert$ は、$\mathbb{B}$ のサブセット $S_\pi$ を形成します。各 $v \in S_\pi$ には最小順序の $\alpha(\pi, v)$ があり、レベル $\alpha(\pi, v)$ の名前によってこの値が与えられます。 $\mathbf{V}$ に置き換えることにより、順序数 $\alpha(\pi, v)$ がセットを形成します。 $\alpha^*$ をそれらすべての上の順序数とします。レベルの再帰によって、最大 $\alpha^*$ のレベルの名前がセットを形成します。 $\kappa$ を、$(\tau, 1)$ とそのような $\tau$ とのすべてのペアのセットとする。次に、$S_\pi$ のすべての値が $\operatorname{dom}(\kappa)$ の名前に使用されます。したがって、$\exists y\, \varphi(\pi, y)$ と $\exists y \in \kappa\ \varphi(\pi, y)$ は、@lem:fpax-bounded による同じ値 $\bigvee S_\pi$ を持ち、次のように主張します。 $\varphi$ が $\sigma$ 上の関数である場合、その値のセットは $\kappa$ のサブセットであり、分離するとそれが得られます。

*基礎。* $c$ が、「$\sigma$ には要素があり、$\sigma$ の要素は $\sigma$ から素ではない」というステートメントのゼロ以外の値であるとします。 $\pi$ と $c \wedge \lVert \pi \in \sigma \rVert \ne 0$ の名前の中には、最もレベルの低い名前があります。 $\sigma$ の $\pi$ の要素は、同じプロパティを持つより小さいレベルの名前を与えます。詳細は@exr:fpax-foundationです。

*選択* 名前を $\sigma$ にします。 $\mathbf{V}$ の選択公理により、順序数 $\lambda$ と、$\lambda$ から $\operatorname{dom}(\sigma)$ への関数 $h$ が存在します。 $\sigma$ が空の場合は何もすることはありません。名前 $\pi, \rho$ の場合、$\operatorname{op}(\pi, \rho)$ を 3 回のペアリングによって構築された順序付きペアの名前とします。 $f = \{(\operatorname{op}(\check{\alpha}, h(\alpha)), 1) : \alpha < \lambda\}$にしましょう。次に、$f$ は、値 $1$ を持つ $\check{\lambda}$ 上の関数です。確かに、@lem:fpax-checkによる、$\alpha \ne \beta$の$\lVert \check{\alpha} = \check{\beta} \rVert = 0$。各 $\pi \in \operatorname{dom}(\sigma)$ は $h(\alpha)$ であるため、値 $1$ の $f$ の範囲内になります。同じ補題により、$\check{\lambda}$ は値 $1$ を持つ順序数です。したがって、「各セットは関数の下の順序数のイメージに含まれている」という文の値は $1$ になります。これは、上記の公理によって、選択公理を意味します。$x$ を空でないセットのセットとし、$f$ を $\bigcup x$ を含むセットに順序数をマップします。次に、各 $y \in x$ で、$f(\alpha) \in y$ など、最小の $\alpha$ を持つ要素 $f(\alpha)$ を選択します。
:::

::: example ex:fpax-separation (内包表記の名前)
このセクションの開始時に、$x \ne \sigma$ を含むすべての $x \in \tau$ のセットとして $\rho = \{(\emptyset, a), (\check{1}, b)\}$ が見つかりました。 @eq:fpax-separationです。テストとして、$\lVert \sigma \in \rho \rVert = (a \wedge \lVert \sigma = \emptyset \rVert) \vee (b \wedge \lVert \sigma = \check{1} \rVert) = (a \wedge b) \vee (b \wedge a) = 0$ を計算します。ただし、$\sigma \in \tau$ の値は $b$ です。式 $x \ne \sigma$ から $\sigma$ が削除されました。
:::

## 証人は必ずいるのでしょうか？

結合は、その各メンバーよりも大きくなる可能性があります。したがって、$\lVert \exists x\, \varphi(x) \rVert = 1$ は、$\tau$ という 1 つの名前に $\lVert \varphi(\tau) \rVert = 1$ があるとはすぐには言いません。すべての名前を合わせて、それは真実です。

::: lemma lem:fpax-maximum (最大原理)
おそらく名前が含まれている各式 $\varphi(x)$ に対して、$\lVert \varphi(\tau) \rVert = \lVert \exists x\, \varphi(x) \rVert$ を含む $\mathbb{B}$ 名 $\tau$ があります。
:::

このアイデアは、結合部分をばらばらの部分に切断し、各部分に適切な名前を 1 つ付けて、それらの名前を貼り合わせるというものです。証明は @exr:fpax-maximum で、$\mathbf{V}$ で選択した公理を使用します。 ZFC または CH の補題は必要ありません。セクション 5.7 の関係 $\Vdash$ についても同じ原則があります。

::: check chk:fpax-bvm-zfc
1. その $\lVert \neg \neg \varphi \rVert = \lVert \varphi \rVert$ を使用する微積分のルールはどれですか?この法則がなければ代数では何が失われるでしょうか?
2. $\sigma = \{(\emptyset, a)\}$ にしましょう。代数 $\{0, a, b, 1\}$ 上の 4 つの名前 $\chi: \operatorname{dom}(\sigma) \to \mathbb{B}$ をリストします。 $\lVert \chi \subseteq \sigma \rVert = 1$ はどちらに対応しますか?
3. 置換の証明では、なぜ名前ではなく最小順序を採用するのでしょうか?
4. 学生は「@cor:fpax-independence は、$\lVert \bot \rVert = 0 \ne 1$ 以来、ZFC が一貫していることを証明しています。」と言いました。なにが問題ですか？
:::
