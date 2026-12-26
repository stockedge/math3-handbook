---
title: 独自性、構成、限界
---

このセクションでは 3 つの一般的な事実を証明します。関手は、同型までの左随伴を最大 1 つ持ちます。付属語が構成されます。右アジョイントは限界を保持し、左アジョイントはコリミットを保持します。 3 番目の事実は、随伴物の存在に関する主なテストです。

## 随伴体はユニークです

::: theorem thm:adj-unique (随伴体はユニークです)
$G \colon \mathcal{D} \to \mathcal{C}$ を、単位 $\eta$ および $\eta'$ を持つ 2 つの左随伴 $F$ および $F'$ を持つ関手とします。この場合、オブジェクト $X$ ごとに、$G(\theta_X) \circ \eta_X = \eta'_X$ との自然同型写像 $\theta \colon F \Rightarrow F'$ が 1 つだけ存在します。同様に、関手の 2 つの右随伴関数は自然に同型です。
:::

::: proof
@thm:adj-universal-arrows、$(F(X), \eta_X)$、$(F'(X), \eta'_X)$ はどちらも $X$ から $G$ へのユニバーサルアローです。したがって、$G(\theta_X) \circ \eta_X = \eta'_X$ を持つ $\theta_X \colon F(X) \to F'(X)$ は 1 つだけ、$G(\theta'_X) \circ \eta'_X = \eta_X$ を持つ $\theta'_X \colon F'(X) \to F(X)$ は 1 つだけ存在します。次に、$G(\theta'_X \circ \theta_X) \circ \eta_X = \eta_X$、$1_{F(X)}$ は同じプロパティを持っているため、一意性により $\theta'_X \circ \theta_X = 1_{F(X)}$ になります。同様に、$\theta_X \circ \theta'_X = 1_{F'(X)}$、$\theta_X$も同型です。

自然さを求めるなら、$u \colon X \to X'$ とします。 $\eta$ と $\eta'$ の自然性により、
$$ G(F'(u) \circ \theta_X) \circ \eta_X = G(F'(u)) \circ \eta'_X = \eta'_{X'} \circ u , $$
$$ G(\theta_{X'} \circ F(u)) \circ \eta_X = G(\theta_{X'}) \circ \eta_{X'} \circ u = \eta'_{X'} \circ u . $$
$F'(u) \circ \theta_X$ と $\theta_{X'} \circ F(u)$ はどちらも $h \colon F(X) \to F'(X')$ と $G(h) \circ \eta_X = \eta'_{X'} \circ u$ の射であるため、等しいです。右随伴文のステートメントは二重ステートメントであり、$F$ からオブジェクト $Y$ へのユニバーサル矢印が付いています。
:::

::: lean thm:adj-unique
:::

したがって、関手の左随伴について話すことができます。左随伴の各記述は、単位を尊重する一意の同型に至るまで、同じオブジェクトを与えます。たとえば、$S$ 上の自由アーベル群は、$\mathbb{Z}^{(S)}$ として、その交換子の部分群を法とする自由群として、または $S$ 上の自由 $\mathbb{Z}$ モジュールとして構築できます。 @thm:adj-unique によれば、これら 3 つの構造は、それぞれが同じ忘却関手の左随伴であることがわかれば、計算を行わなくても一致します。

## 付属語を構成する

::: proposition prop:adj-compose (付属品の構成)
$F \colon \mathcal{C} \to \mathcal{D}$ と $F' \colon \mathcal{D} \to \mathcal{E}$ を、付加関数 $F \dashv G$ と $F' \dashv G'$ を持つ関手とします。次に、全単射による $F' \circ F \dashv G \circ G'$
$$ \mathcal{E}(F'(F(X)), Z) \xrightarrow{\ \varphi'\ } \mathcal{D}(F(X), G'(Z)) \xrightarrow{\ \varphi\ } \mathcal{C}(X, G(G'(Z))) . $$
:::

::: proof
2 つの全単射を組み合わせたものが全単射です。 $u \colon X_1 \to X$、$h \colon F'(F(X)) \to Z$、および $k \colon Z \to Z_1$ の場合、$\varphi'$ の場合は @eq:adj-natural、$u$ の代わりに $F(u)$ を使用すると、$\varphi'(k \circ h \circ F'(F(u))) = G'(k) \circ \varphi'(h) \circ F(u)$ になります。次に、$k$ の代わりに $G'(k)$ を使用して、$\varphi$ を @eq:adj-natural とすると、次のようになります。
$$ \varphi(\varphi'(k \circ h \circ F'(F(u)))) = G(G'(k)) \circ \varphi(\varphi'(h)) \circ u , $$
これはコンポジットの @eq:adj-natural です。
:::

::: lean prop:adj-compose
:::

3 つのインスタンスは、@prop:adj-compose と @thm:adj-unique がどのように連携するかを示しています。

1. 自由群関手 $F \colon \mathsf{Set} \to \mathsf{Grp}$ は忘却関手 $U$ に随伴されたままになり、アーベル化は包含 $I \colon \mathsf{Ab} \to \mathsf{Grp}$ (@prop:adj-abelianization) に随伴されたままになります。したがって、$S \mapsto F(S)^{\mathrm{ab}}$ は、アーベル群の忘却関手である $U \circ I$ に随伴したままになります。自由アーベル群 $\mathbb{Z}^{(S)}$ は、同じ関手 (@ex:adj-free-three) に随伴されたままになります。 @thm:adj-unique、$F(S)^{\mathrm{ab}} \cong \mathbb{Z}^{(S)}$、$s$から$e_s$まで各文字のクラスを送る同型写像により。
2. グループ リングはユニット (@sec:adj-gallery) に隣接したままであるため、$S \mapsto \mathbb{Z}[F(S)]$ は $R \mapsto R^{\times}$ に隣接したままになり、セットとして表示されます。環準同型 $\mathbb{Z}[F(S)] \to R$ は、$S$ から $R$ の単位への写像です。 $S = \{x\}$、$F(S) \cong \mathbb{Z}$、および環 $\mathbb{Z}[\mathbb{Z}]$ の場合、ローラン多項式 $\mathbb{Z}[x, x^{-1}]$ の環であり、その可換環 $R$ への準同型は $R$ の単位です。
3. セット $Y$ および $Y'$ の場合、関手 $(- \times Y) \times Y'$ は、@prop:adj-exponential を 2 回使用することにより、$((-)^{Y'})^Y$ に隣接したままになります。これは、$(-)^{Y \times Y'}$ に左隣接した $- \times (Y \times Y')$ と同型です。右随伴の場合は @thm:adj-unique、$(Z^{Y'})^Y \cong Z^{Y \times Y'}$、当然 $Z$ になります。

## 右随伴は制限を保持します

::: theorem thm:adj-preserves-limits (右随伴は制限を保持します)
$F \dashv G$ を $G \colon \mathcal{D} \to \mathcal{C}$ の付属語とします。次に、$G$ は $\mathcal{D}$ に存在するすべての制限を保存し、$F$ は $\mathcal{C}$ に存在するすべてのコリミットを保存します。
:::

::: proof
$D \colon J \to \mathcal{D}$ を極限 $(L, p)$ を持つ図とする。 $G$ は関手であるため、$(G(L), G p)$ は $G \circ D$ 上の円錐になります。 $(T, t)$ を $G \circ D$ 上の円錐とし、$t_i \colon T \to G(D(i))$ とします。 $J$ の $u \colon i \to j$ の場合、@eq:adj-natural-inverse は次のようになります。
$$ D(u) \circ \varphi^{-1}(t_i) = \varphi^{-1}(G(D(u)) \circ t_i) = \varphi^{-1}(t_j) , $$
したがって、転置 $\varphi^{-1}(t_i) \colon F(T) \to D(i)$ は $D$ 上に円錐を形成します。 $v \colon T \to G(L)$ の場合、@eq:adj-natural-inverse は $\varphi^{-1}(G(p_i) \circ v) = p_i \circ \varphi^{-1}(v)$ になります。 $\varphi^{-1}$ は 1 対 1 であるため、$G(p_i) \circ v = t_i$ は $p_i \circ \varphi^{-1}(v) = \varphi^{-1}(t_i)$ のときに正確に成立します。 @def:lim-limit とは、すべての $i$ に対して、$p_i \circ m = \varphi^{-1}(t_i)$ を持つ $m \colon F(T) \to L$ が 1 つだけ存在します。したがって、$v = \varphi(m)$ は、すべての $i$ に対する $G(p_i) \circ v = t_i$ との 1 つの射であり、$(G(L), G p)$ は $G \circ D$ の制限です。 $F$ のステートメントはデュアル ステートメントです。
:::

::: lean thm:adj-preserves-limits
:::

@fig:adj-preserves は証明を全単射の連鎖として書き込みます ($X$ では自然です)。 @prop:lim-representation のように、最初と 3 番目は付加から来ており、2 番目は極限から来ています。

::: figure fig:adj-preserves {fig=f6-adj-preserves width=0.9}
右随伴語が全単射の連鎖として制限を保持することの証明。 $F \dashv G$ とし、$D$ を制限付きの $F$ のコドメイン内の図とします。射 $X \to G(\lim D)$ は射 $F(X) \to \lim D$ に加法により対応し、これらは $F(X)$ から $D$ までの錐体に極限により対応します。各脚の付加により、これらは $X$ から $G \circ D$ までのコーンに対応します。したがって、$G(\lim D)$、脚 $G(p_i)$ では、$G \circ D$ の制限になります。プログラムは、$Y = \{0, 1\}$ を持つ有限集合上の付加 $- \times Y \dashv (-)^Y$ と、$B = \{0, \dots, 5\}$ から $C = \{0, 1, 2\}$ までの並列ペア $f(b) = b \bmod 3$ と $g(b) = 2b \bmod 3$ を取得します。最大 $2$ 要素を持つ各セット $X$ に対して、チェーンの 4 つのセットを構築し、それらが同じサイズであることを確認します。各 $h \colon X \to E^Y$ について、イコライザーの $E$ を使用して、$x \mapsto (y \mapsto h(x)(y))$ から $B^Y$ へのレッグが $X$ から $G \circ D$ を経由するコーンであることもチェックします。
:::

これは、第 5 章のパターンを説明しています。@prop:lim-grp-creates が手動で示したように、忘却関手 $U \colon \mathsf{Grp} \to \mathsf{Set}$ には左随伴結合があるため、制限が維持されます。環、加群、アーベル群の忘却関手についても同じことが当てはまります。 @fig:adj-preserves の関手 $(-)^Y$ は、$f$ および $g$ のイコライザー $E = \{0, 3\}$ を保持します。マップ $Y \to B$ は、その値が $E$ にある場合、両方の合成値が正確に等しくなります。逆の方向では、アーベル化は左随伴なので、自由積 $G \ast H$ のアーベル化はアーベル群の共積 $G^{\mathrm{ab}} \oplus H^{\mathrm{ab}}$ になります。

制限自体は随伴です。 $\Delta \colon \mathcal{C} \to \mathcal{C}^J$ がオブジェクトを定数図に送信します。 $D$ 上の頂点 $T$ を持つ円錐は自然変換 $\Delta(T) \Rightarrow D$ であるため、極限の定義では $\mathcal{C}^J(\Delta(T), D) \cong \mathcal{C}(T, \lim D)$ となります。 $J$ の形状のすべての図に制限がある場合、$\Delta \dashv \lim$、同様に $\operatorname{colim} \dashv \Delta$。 2 つのオブジェクトを持つ個別の $J$ の場合、これは @sec:adj-gallery の付加物 $\Delta \dashv \times$ です。

## 随伴項のない関手

空のダイアグラムには、その限界として終端オブジェクトがあり、その限界として最初のオブジェクトがあります。したがって、右アジョイントは終端オブジェクトを終端オブジェクトに送信し、左アジョイントは初期オブジェクトを初期オブジェクトに送信します。これにより、一部の関手に随伴項がないことが簡単に証明されます。

1. 忘却関手 $U \colon \mathsf{Grp} \to \mathsf{Set}$ には右随伴項がありません。 $\mathsf{Grp}$ では自明なグループが初期化されていますが、$U$ では $\mathsf{Set}$ では初期化されていない 1 つの点を持つセットに送信されます。
2. 自由群関手 $F \colon \mathsf{Set} \to \mathsf{Grp}$ には左随伴結合がありません。ワンポイントセットは$\mathsf{Set}$では終端ですが、$F$は$\mathsf{Grp}$では終端ではない$\mathbb{Z}$に送信します。
3. フィールドからセットへの忘却関手には左随伴結合がありません。左随伴は空のセットを初期フィールドに送信しますが、@prop:lim-fields までには初期フィールドは存在しません。これは新しい言語での @sec:adj-free の引数です。

製品にはより詳細なテストが行われます。ここから、$D \colon \mathsf{Set} \to \mathsf{Top}$ は図ではなく、@prop:adj-discrete-indiscrete の離散関手です。これは左随伴なので、限界が保存されます。離散空間の有限積は離散的であるため、終端オブジェクトと有限積が保存されます。しかし、それは無限の積を保存するわけではありません。離散空間 $\{0, 1\}$ の $\mathsf{Top}$ の積 $\{0, 1\}^{\mathbb{N}}$ は積トポロジーを持ち、各基本開集合は有限個の座標のみを固定するため、開いた点はありません。 $D$ がこの積を保存した場合、点上の同一性である $D(\{0, 1\}^{\mathbb{N}})$ からこの積への写像は準同型写像になります。したがって、$D$ は右随伴ではありません。

@thm:adj-preserves-limits の逆はほぼ真です。フレイドの随伴関手定理では、極限を保持する完全な局所小圏からの関手は、サイズ条件、つまり解集合条件 [@freyd1964] を満たす場合、左随伴関数を持ちます。第 7 章がそれを証明しています。

::: check chk:adj-preserves
1. 多項式環 $\mathbb{Z}[S]$ は忘却関手 $\mathsf{CRing} \to \mathsf{Set}$ に隣接したままになり、$\mathbb{Z}[S] \otimes \mathbb{Z}[T]$ は $\mathsf{CRing}$ の共積になります。 $\mathbb{Z}[S] \otimes \mathbb{Z}[T] \cong \mathbb{Z}[S \sqcup T]$ を表示するには、@thm:adj-preserves-limits を使用します。
2. 包含 $I \colon \mathsf{Ab} \to \mathsf{Grp}$ には右随伴体がありますか?併製品 $\mathbb{Z} \oplus \mathbb{Z}$ でテストしてください。
3. 忘却関手 $U \colon \mathsf{Top} \to \mathsf{Set}$ には両方の随伴項があります。どの限界と限界が維持されますか?
:::
