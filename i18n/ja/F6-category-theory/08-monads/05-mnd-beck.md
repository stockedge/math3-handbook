---
title: ベックのモナディシティ定理
---

比較関手 $K \colon \mathcal{D} \to \mathcal{C}^T$ はモノイドと尖った集合の同型写像であり、空間の同型ではありません。このセクションでは、$K$ がいつ等価であるかを尋ねます。 **ベックの定理** は、特別な形式の等化器に関する条件で答えます。

## スプリット・コイコライザー

::: definition def:mnd-split-coequalizer (スプリット・コイコライザー)
カテゴリ内の **分割等化器** は、射線 $f, g \colon A \to B$、$e \colon B \to C$、$s \colon C \to B$、および $t \colon B \to A$ の図です。
$$ e \circ f = e \circ g , \qquad e \circ s = 1_C , \qquad f \circ t = 1_B , \qquad g \circ t = s \circ e . $$
:::

::: lean def:mnd-split-coequalizer
:::

名前は正当です。$e$ は、$f$ と $g$ の [[coequalizer]] です。 $h \colon B \to Z$ が $h \circ f = h \circ g$ を満たすようにします。それから
$$ h = h \circ f \circ t = h \circ g \circ t = h \circ s \circ e , $$
したがって、$h$ は $e$ を $h \circ s$ で因数分解します。 $e$ は [[分割エピモーフィズム|分割エピモーフィズム]] であり、したがってエピモーフィズム (@def:cat-split) であるため、因数分解は独特です。 4 つの方程式は合成間の方程式であるため、すべての関手は分割コイコライザーを分割コイコライザーに送信します。これが定義の理由です。分割コイコライザーは、すべての関手が保持するコイコライザーです。 @fig:mnd-split は図とメイン インスタンスを描画します。

::: figure fig:mnd-split {fig=f6-mnd-split width=0.9}
分割等化器とその 2 つのセクション、およびモナドのすべての代数が与える分割等化器。左: 2 つのマップ $f, g \colon A \to B$、1 つのマップ $e \colon B \to C$、およびセクション $s \colon C \to B$ および $t \colon B \to A$。方程式は $e \circ f = e \circ g$、$e \circ s = 1$、$f \circ t = 1$、$g \circ t = s \circ e$ で、$e$ は $f$ と $g$ の等化器になります。右: モナド $T$ の代数 $(X, a)$、コイコライザー $a$ とセクション $\eta_X$ および $\eta_{T(X)}$ を備えたペア $\mu_X$、$T(a)$。プログラムは、おそらくモナドの $6$ 代数のそれぞれと、$1$、$2$、または $3$ 点を持つ集合上のべき乗集合モナドの $9$ 代数のそれぞれについて、4 つの方程式をチェックします。
:::

3 つの例が続きます。

1. *代数。* $(X, a)$ を $T$ の代数とします。 $f = \mu_X$、$g = T(a)$、$e = a$、$s = \eta_X$、$t = \eta_{T(X)}$ を考えてみましょう。 4 つの方程式は、代数の結合法則、その単位法則、モナドの左単位法則、および自然性 $T(a) \circ \eta_{T(X)} = \eta_X \circ a$ です。
2. *全射。* $\mathsf{Set}$ では、$e \colon B \to C$ をセクション $s$ を持つ全射とします。 2 つの投影 $f$ および $g$ を持つ $A = \{(b, b') : e(b) = e(b')\}$ とし、$t(b) = (b, s(e(b)))$ とします。次に$f \circ t = 1$と$g \circ t = s \circ e$。
3. *べき等を分割します。* $e \circ s = 1_C$ とし、$p = s \circ e$ を置きます。次に、$e \circ p = e \circ s \circ e = e$ 以降、$1_B, p \colon B \to B$、$e$、$s$、および $t = 1_B$ がスプリット コイコライザーを形成します。

$G \colon \mathcal{D} \to \mathcal{C}$ を関数とします。 $G(f)$ と $G(g)$ が $\mathcal{C}$ のスプリット コイコライザーの一部である場合、$\mathcal{D}$ のペア $f, g \colon A \to B$ は $G$ スプリットになります。このようなペアのコイコライザーを作成することは、制限 (@def:lim-preserves) を作成することと同じです。

## モナド関数

::: definition def:mnd-monadic (モナディックファンクター)
関手 $G \colon \mathcal{D} \to \mathcal{C}$ が左随伴 $F$ を持ち、モナド $T = G F$ の比較関手 $K \colon \mathcal{D} \to \mathcal{C}^T$ が [[圏の等価性|圏の等価性]] である場合、関手 $G \colon \mathcal{D} \to \mathcal{C}$ は **モナド** です。
:::

::: lean def:mnd-monadic
:::

したがって、$\mathcal{D}$ のオブジェクトは、同値までの $T$ の代数です。 3 つの例が続きます。

1. 忘却関手 $\mathsf{Mon} \to \mathsf{Set}$ はモナドであり、$K$ は同型 (@thm:mnd-list-monoids) です。
2. 尖った集合から $\mathsf{Set}$ への忘却関手はモナドであり、おそらくモナドです。
3. 各モナド $T$ では、その比較関手は @thm:mnd-initial-terminal の一意性による $\mathcal{C}^T$ の同一性であるため、関手 $U^T \colon \mathcal{C}^T \to \mathcal{C}$ はモナディックです。

::: theorem thm:mnd-beck (ベックのモナディシティ定理)
$G \colon \mathcal{D} \to \mathcal{C}$ に左随伴 $F$ を持たせます。次に、$G$ が $G$ 分割ペアの等化器を作成するとき、$G$ はまさにモナドです。
:::

::: proof
この条件により $G$ がモナドになることを証明し、@exr:mnd-beck がその逆を証明します。 $\eta$ と $\varepsilon$ を単位とカウントとし、$T = G F$ と $K$ を比較関数とします。

1. *無料プレゼンテーションは $G$ 分割です。* $(X, a)$ を代数とします。 $\mathcal{D}$ のペア $F(a), \varepsilon_{F(X)} \colon F T(X) \to F(X)$ は、$G$ から $T(a)$ および $\mu_X$ に進みます。上記の最初の例では、$a$ と $s = \eta_X$ および $t = \eta_{T(X)}$ は、このペアの分割イコライザーです。
2. *$K$ は [[本質的に全射関数|本質的に全射]]です。* 仮説により、ステップ 1 ではペアの等化器 $q \colon F(X) \to Y$ と、$\varphi \circ G(q) = a$ との同型写像 $\varphi \colon G(Y) \to X$ が得られます。 $\varphi$ が代数 $K(Y) \to (X, a)$ の射、つまり $\varphi \circ G(\varepsilon_Y) = a \circ T(\varphi)$ であることを示します。マップ $G(q) = \varphi^{-1} \circ a$ は分割エピモーフィズムであり、$T(G(q))$ も同様です。したがって、$T(G(q))$ の後に両側を比較するだけで十分です。 $q$ における $\varepsilon$ の自然性は $\varphi \circ G(\varepsilon_Y) \circ T(G(q)) = \varphi \circ G(q) \circ \mu_X = a \circ \mu_X$ になります。反対側は$a \circ T(\varphi \circ G(q)) = a \circ T(a)$です。これらは、$(X, a)$ の結合法則によって一致します。代数の射が $\mathcal{C}$ の同型である場合、その逆も代数の射です。ということで$K(Y) \cong (X, a)$。
3. *各 $\varepsilon_Y$ はコイコライザーです。* ペア $F G(\varepsilon_Y), \varepsilon_{F G(Y)} \colon F G F G(Y) \to F G(Y)$ は、$G$ の下で $T(G(\varepsilon_Y))$ および $\mu_{G(Y)}$ になります。これらには、代数 $K(Y)$ からのスプリット イコライザー $G(\varepsilon_Y)$ があります。 $\varepsilon_Y$ における $\varepsilon$ の自然性は、$\varepsilon_Y$ がペアを等しくすることを示しています。 $G$ はコイコライザーを反映しているため、$\varepsilon_Y$ はコイコライザー、つまりエピモーフィズムです。したがって、$G$ は忠実です。$G(h) = G(h')$ から $h \circ \varepsilon_Y = \varepsilon_{Y'} \circ F G(h) = h' \circ \varepsilon_Y$ が得られます。次に、$K(h) = G(h)$ 以来、$K$ は忠実です。
4. *$K$ は完全です。* $u \colon K(Y) \to K(Y')$ を代数の射とすると、$u \circ G(\varepsilon_Y) = G(\varepsilon_{Y'}) \circ T(u)$ になります。 $k = \varepsilon_{Y'} \circ F(u) \colon F G(Y) \to Y'$を入れてください。 $F(u)$ および $\varepsilon_{Y'}$ における $\varepsilon$ の自然性は次のようになります。
$$ k \circ \varepsilon_{F G(Y)} = \varepsilon_{Y'} \circ F G(\varepsilon_{Y'}) \circ F T(u) = \varepsilon_{Y'} \circ F(u \circ G(\varepsilon_Y)) = k \circ F G(\varepsilon_Y) . $$
ステップ 3 で、一部の $h \colon Y \to Y'$ に対して $k = h \circ \varepsilon_Y$。次に、$\eta$ の三角形の同一性と自然性により、$G(h) = G(h) \circ G(\varepsilon_Y) \circ \eta_{G(Y)} = G(k) \circ \eta_{G(Y)} = G(\varepsilon_{Y'}) \circ \eta_{G(Y')} \circ u = u$ になります。
5. *結論* $K$ は完全に忠実であり、[[本質的に全射関数|本質的に全射]]であるため、等価です (@thm:eqv-criterion)。
:::

::: lean thm:mnd-beck
:::

## 代数圏はモナディックです

::: proposition prop:mnd-grp-monadic (Groups, rings and modules are monadic) {lean="none: Mathlib has the theorem of Beck but not its hypotheses for groups, rings and modules, and each case needs the creation of split coequalizers, which is long"}
$\mathsf{Grp}$、$\mathsf{CRing}$、$\mathsf{Mod}_R$ から $\mathsf{Set}$ までの忘却関手はモナディックです。
:::

::: proof
$\mathsf{Grp}$ の証明を示します。自由基は左随伴 (@prop:adj-free-group) です。 $f, g \colon A \to B$ を準同型とし、$e \colon B \to C$、$s$、および $t$ を基礎となるマップの分割等化器とします。 $C$ に $c \cdot c' = e(s(c) s(c'))$ を置きます。 $b, b' \in B$ の場合は、$s(e(b)) = g(t(b))$ と $b = f(t(b))$ があります。
$$ e(b) \cdot e(b') = e(g(t(b) \, t(b'))) = e(f(t(b) \, t(b'))) = e(b b') . $$
したがって、$e$ は積を保存し、同じ方法で同一性と逆数を保存します。 $e$ は全射なので、$B$ の群法則は $C$ に伝わり、これが $e$ が準同型である $C$ 上の唯一の群構造です。 $h \colon B \to H$が$h \circ f = h \circ g$との準同型なら$h = (h \circ s) \circ e$、同じ計算で$h \circ s$は$h(s(e(b)) s(e(b'))) = h(b b')$からの準同型です。したがって、$e$ は $\mathsf{Grp}$ のコイコライザーです。準同型 $q \colon B \to Y$ に等化器 $U(q)$ がある場合、全単射 $\varphi$ と $\varphi \circ q = e$ も準同型なので、$q$ も等化器です。したがって、$U$ はこれらのイコライザーを作成し、@thm:mnd-beck が適用されます。

リングの加算と乗算、モジュールの加算と各スカラー乗算など、各演算で同じ計算が行われます。左の随伴物は多項式リングと自由モジュール (@ex:adj-free-three) です。
:::

同じ議論が $\mathsf{Ring}$ にも当てはまります。その左随伴 (@thm:aft-general によって、または明示的に) は、可換でない変数の多項式の環です。それぞれの場合において、$\mathsf{Set}^T$ は、等価になるまでの、指定された操作と法則を持つ構造のカテゴリです。

## スペースはモナディックではありません

::: proposition prop:mnd-top-not-monadic (Spaces are not monadic) {lean="none: this library has only the left adjoint, not the claim that the functor is not monadic"}
忘却関手 $U \colon \mathsf{Top} \to \mathsf{Set}$ には左随伴項があり、モナディックではありません。
:::

::: proof
左随伴は離散空間関手 $D$ (@prop:adj-discrete-indiscrete) です。付属語の全単射はそれ自体にマップを送信するため、単位と単位は単位マップになります。したがって、モナド $U D$ はアイデンティティ モナドです。 @thm:mnd-initial-terminal、$K = U$ の後の 3 番目のインスタンスまでに、フルではありません。したがって、$K$ は等価ではありません。

@thm:mnd-beck に関しては、$U$ は $U$ 分割ペアの等化器を反映しません。 $Y$ を $\{0, 1\}$ 上の離散空間とし、$Y'$ を非離散空間とします。恒等マップ $q \colon Y \to Y'$ はペア $1_Y, 1_Y$ を等化します。$U(q)$ は $\mathsf{Set}$ 内の $1, 1$ の分割等化器です。ただし、恒等マップ $Y' \to Y$ は連続ではないため、$1_Y$ は $q$ を因数分解しません。
:::

したがって、忘却関手のモナドの代数は演算と方程式のみを参照します。トポロジはこの形式ではありません。 @sec:mnd-ultrafilter は、リストの代わりに限外フィルターを使用した、コンパクト ハウスドルフ空間がこの形式であることを示しています。

::: check chk:mnd-beck
1. 尖った集合 $(X, x_0)$ 上のおそらくモナドの代数の分割等化器では、$T(T(X))$ の 2 つの新しい点上の $T(a)$ は何ですか?
2. すべての関手が分割コイコライザーを保存するのに、すべての関手がコイコライザーを保存するわけではないのはなぜですか?
3. 忘却関手 $\mathsf{Haus} \to \mathsf{Set}$ はモナディックですか?離散空間はハウスドルフであるという事実を利用します。
:::
