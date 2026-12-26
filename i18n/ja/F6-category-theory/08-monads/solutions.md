---
title: ソリューション
---

## 自分自身を確認してください

::: answer chk:mnd-examples
1. $\mu_X([[b], [\,], [a, b], [a]]) = [b, a, b, a]$、および$\eta_X^\ast([b, a]) = [[b], [a]]$。
2. $\{\{a\}\}$ と $\{\varnothing, \{a\}\}$ を設定します。
3. $\mu_X(2, (2, x)) = (4, x) = (1, x)$、$\mathbb{Z}/3$の$4 = 1$以来。そして、$\eta_{T(X)}(1, x) = (0, (1, x))$。$\mu_X$ が $(1, x)$ に送り返します。
:::

::: answer chk:mnd-definition
1. $G F(X) = (X \times Y)^Y$、$\eta_X(x)$ は関数 $y \mapsto (x, y)$ です。これは、@sec:mnd-programs と $S = Y$ の状態モナドです。
2. 最初のマップはモノトーンで、$x$、$c(c(x)) = c(x)$ ごとに $x \le c(x)$ なので、モナドです。 2つ目は$0 \le 1$ではなく$c(0) = 2 > 1 = c(1)$なので単調ではありません。 So it is not a functor.
3. $T(T(S))$ の要素は、自由群 $F(S)$ の要素内のワードとその逆数です。マップ $\mu_S$ は、それを $F(S)$ で乗算します。削減された単語を次々に書き込み、その後削減します。指数が $-1$ の単語は、文字の順序を逆にして反転して書きます。
:::

::: answer chk:mnd-algebras
1. 製品 $x y = \max(x, y)$ とユニット $0$。
2. いいえ。無限集合 $A \subseteq \mathbb{N}$ には、$\mathbb{N}$ の最大要素も最小上限もありません。 @prop:mnd-power-set-algebras により、$a(A)$ がその最小上限となります。
3. $x_i$ が閉じているものとし、$m$ を最大下限とします。次に、$m \le x_i$ は $i$ ごとに $c(m) \le c(x_i) = x_i$ を与えるので、$c(m) \le m$ になります。 $m \le c(m)$ を使用すると、$c(m) = m$ になります。
:::

::: answer chk:mnd-kleisli
1. 同一性は $\eta_X(x) = \{x\}$ であり、対角関係 $\{(x, x) : x \in X\}$ です。
2. $(g \circ_T f)(0) = g(0) \, g(0) = [0, 1, 0, 1]$、および$(f \circ_T g)(0) = f(0) \, f(1) = [0, 0, 1, 1]$。
3. $K(G)$ は、$G$ と、$G$ で計算された $G$ の要素の単語とその逆要素を乗算するマップを含むセットです。
:::

::: answer chk:mnd-beck
1. $T(a) = a + 1$。 $T(X)$ にある内側の新しいポイントを $a(\ast) = x_0$ に送信し、外側の新しいポイントを $T(X)$ の新しいポイントに送信します。
2. 分割コイコライザーは、コンポジット間の 4 つの方程式によって与えられ、すべての関手が保持します。これらの方程式により、他の条件のないコイコライザーになります。一般に、等化器は、圏のすべての射を参照する普遍的特性によって与えられます。たとえば、$\mathsf{Grp}$ では、$\mathbb{Z}$ 上の $0$ と $n \mapsto 2n$ のコイコライザーは $\mathbb{Z} \to \mathbb{Z}/2$ ですが、$\mathsf{Set}$ では、同じマップのコイコライザーには無限に多くの要素があります。
3. いいえ。離散空間関手は $U \colon \mathsf{Haus} \to \mathsf{Set}$ に隣接したままで、$\mathsf{Top}$ に関してはモナドが単位であり、$K = U$ です。この $K$ は完全ではありません。通常のトポロジを持つ $\mathbb{R}$ から個別の $\mathbb{R}$ へのアイデンティティ マップは連続していません。
:::

::: answer chk:mnd-ultrafilter
1. $\widehat{A}$ には、$a$ の主要な限外フィルターという 1 つの要素があります。
2. $\eta_{\mathbb{N}}$ の画像は主要な限外フィルターです。 $n$ の主要な限外フィルターには $\{n\}$ が含まれますが、$\mathbb{N} \setminus \{n\}$ を含む限外フィルターには $\{n\}$ は含まれません。
3. セット $(0, 1/n]$ はフィルター ベースを形成するため、限外フィルター補題により、これらは限外フィルター $\mathcal{U}$ に含まれます。 $\mathcal{U}$ が $x \in (0, 1]$ に収束した場合、$(x/2, 1]$ と $(0, x/2]$ は両方とも $\mathcal{U}$ 内にありますが、それらは互いに素です。
:::

::: answer chk:mnd-programs
1. $T(f)(m) = m \gg\!= (\eta \circ f)$。 $f(x) = x + 1$ の場合、$[1, 2]$ を $[2] \, [3] = [2, 3]$ に送信します。
2. 最初のティックは $3$ を返し、状態を $4$ に設定します。 2 つ目は $4$ を返し、状態を $5$ に設定します。
3. `safeDiv 7 2` は `some 3`、`safeDiv 3 0` は `none`、つまり `twoSteps 7 2 0 = none` です。
:::

## 演習

::: solution exr:mnd-maybe-laws
$T(X) = \{a, \ast\}$、$T(T(X)) = \{a, \ast, \ast'\}$、$T(T(T(X))) = \{a, \ast, \ast', \ast''\}$ と書き、それぞれの新しい点が外側に追加されます。次に、$\eta_X(a) = a$、$\mu_X$ は $a$ と $\ast$ を保持し、$\ast'$ を $\ast$ に送信します。マップ $\eta_{T(X)}$ は包含され、$T(\eta_X)$ は $a \mapsto a$ と $\ast \mapsto \ast'$ を送信します。つまり、$\mu_X \circ \eta_{T(X)}$ と $\mu_X \circ T(\eta_X)$ は $\{a, \ast\}$ の正体です。

マップ $\mu_{T(X)}$ は、$a$ と $\ast$ を保持し、$\ast'$ と $\ast''$ を $\ast'$ に送信します。マップ $T(\mu_X)$ は $a$ を保持し、$\ast$ と $\ast'$ を $\ast$ に送信し、$\ast''$ を $\ast'$ に送信します。 $\mu_X$ を含む両方のコンポジットは、$a$ を $a$ に送信し、3 つの新しいポイントを $\ast$ に送信します。

$f \colon \{a, b\} \to \{a\}$ の場合、$T(f) \circ \mu_{\{a, b\}}$ と $\mu_{\{a\}} \circ T(T(f))$ の両方が $a$ と $b$ を $a$ に送信し、2 つの新しいポイントを $\ast$ に送信します。
:::

::: solution exr:mnd-maybe-algebras
単位法則 $a \circ \eta_X = 1$ では、$x \in X$ は $a(x) = x$ となります。したがって、$a$ は $x_0 = a(\ast)$ によって与えられ、$X$ は空ではありません。逆に、$a$ を $X$ 上の $a(\ast) = x_0$ のアイデンティティーとします。結合法則は $X$ に当てはまります。内側の新しいポイントでは、$\mu_X$ は $\ast$ に続いて $x_0$ を与え、一方、$T(a)$ は $a(\ast) = x_0$ に続いて $x_0$ を与えます。外側の新しいポイントでは、両方のパスが $\ast$ を与え、次に $x_0$ を与えます。写像 $f$ は、$f \circ a = b \circ T(f)$ のときの射 $(X, a) \to (Y, b)$ です。 $X$ ではこれが常に当てはまり、$\ast$ では $f(x_0) = y_0$ になります。
:::

::: solution exr:mnd-ab-monad
モナドは、$S$ を有限形式和 $\sum n_s e_s$ の集合 $\mathbb{Z}^{(S)}$ に送信し、写像 $f$ から $\sum n_s e_s \mapsto \sum n_s e_{f(s)}$ を送信します。ユニットは$\eta_S(s) = e_s$です。カウント $\varepsilon_A$ は、$A$ で計算された $\sum n_a e_a$ を $\sum n_a a$ に送信するため、$\mu_S$ は、$\mathbb{Z}^{(S)}$ の要素 $v$ の正式な合計 $\sum n_v e_v$ を、$\mathbb{Z}^{(S)}$ の合計 $\sum n_v v$ に送信します。こちらは$\mu_S(2 e_u + 3 e_v) = 2(e_x - e_y) + 3 e_y = 2 e_x + e_y$。
:::

::: solution exr:mnd-two-point
@prop:mnd-closure-operator により、モナドは $x \le c(x)$ および $c(c(x)) = c(x)$ を含むモノトーン $c$ になります。次に、$c(1) = 1$、$c(0)$ は $0$ または $1$ になります。どちらの選択肢も単調で冪等です。 1つ目はアイデンティティです。 2 番目には $c(0) = c(1) = 1$ があり、$c(0) \not\le 0$ 以降、代数は $1$ のみです。
:::

::: solution exr:mnd-kleisli-partial
部分関数 $f \colon X \to Y$ の場合、マップ $L(f) = \varepsilon_{F(Y)} \circ F(f)$ は、$f$ が定義されている $f$ と一致し、他の点と $\ast$ を $\ast$ に送信するマップ $X + 1 \to Y + 1$ です。部分関数 $f$ は $L(f)$ から $X$ までの制限なので、$L$ が忠実です。指向集合のマップ $g \colon X + 1 \to Y + 1$ は $\ast$ を $\ast$ に送信するため、$g(x) \ne \ast$ で $x$ で定義した部分関数の $L$ になります。つまり、$L$はいっぱいです。尖ったセット $(Y, y_0)$ は、$Y \setminus \{y_0\}$ 上の恒等であるマップによって $L(Y \setminus \{y_0\})$ と同型であり、$y_0$ を $\ast$ に送信します。したがって、$L$ は [[本質的に全射関数|本質的に全射]] であり、@thm:eqv-criterion による等価です。各 $X + 1$ の新しいポイント $\ast$ を $\ast \ne 0$ で完全に修正します。したがって、$L$ は同型ではありません。$L(X)$ の基点は常に $\ast$ であるため、指された集合 $(\mathbb{N}, 0)$ は $L(X)$ の形式ではありません。
:::

::: solution exr:mnd-power-set-algebras
$\sup \{x\} = x$ 以降、単位の法則が成り立ちます。結合法則の場合、$\mathcal{A}$ を部分集合のセットとします。要素 $u$ は、正確に各 $A \in \mathcal{A}$ の上限である場合、つまり、各 $A \in \mathcal{A}$ の $u \ge \sup A$ である場合、$\bigcup \mathcal{A}$ の上限です。つまり$\sup \bigcup \mathcal{A} = \sup \{\sup A : A \in \mathcal{A}\}$。完全な格子ではちょうど $x \le y$ のとき $\sup \{x, y\} = y$ となるため、2 つの構造は逆になります。

このような 2 つの代数間の写像 $f$ は、各 $A$ に対する $f(\sup A) = \sup f(A)$ の射です。これは、$f$ がすべての最小上限を保存することを示します。このようなマップは単調です。$x \le y$ から $f(y) = f(\sup \{x, y\}) = \sup \{f(x), f(y)\} \ge f(x)$ が得られます。
:::

::: solution exr:mnd-action-algebras
単位法では $a(e, x) = x$ となります。 $(g, (h, x))$ の結合法則では、$\mu$ から $(g h, x)$ が得られ、$T(a)$ から $(g, a(h, x))$ が得られるため、$a(g h, x) = a(g, a(h, x))$ となります。これらはアクションの公理です。射は $f(a(g, x)) = b(g, f(x))$ を満たし、つまり $f(g x) = g f(x)$ になります。

$F(X) = G \times X$ にアクション $g (h, x) = (g h, x)$ を付けます。 $G$集合の写像$\varphi \colon G \times X \to Y$は$\varphi(g, x) = g \varphi(e, x)$を満たすので写像$x \mapsto \varphi(e, x)$で決まり、それぞれの写像$X \to Y$が生じる。したがって、$F$ はユニット $\eta_X(x) = (e, x)$ とともに忘却関手と隣接したままになります。カウント単位はアクション マップ $G \times Y \to Y$ なので、$\mu_X(g, (h, x)) = (g h, x)$ です。

$\{0, 1, 2\}$ に対する $\mathbb{Z}/2$ のアクションは、$1$ のイメージ、つまり $p$ と $p^2 = 1$ の順列によって与えられます。そのうちの $4$ は、同一性と 3 つの転置です。
:::

::: solution exr:mnd-ab-monadic
自由アーベル群 $\mathbb{Z}^{(S)}$ は、$U$ (@ex:adj-free-three) に隣接したままになります。 $f, g \colon A \to B$ をアーベル群の準同型とし、$e \colon B \to C$、$s$、$t$ を $U(f)$ と $U(g)$ の分割等化器とします。 @prop:mnd-grp-monadic の証明と同様に、$c + c' = e(s(c) + s(c'))$ は $e(b) + e(b') = e(b + b')$ を満たし、$C$ が群となり、$e$ が準同型になります。 $e(b) + e(b') = e(b + b') = e(b' + b) = e(b') + e(b)$ と $e$ は全射なので、このグループはアーベルです。準同型写像 $h$ を $h \circ f = h \circ g$ で因数分解すると $h \circ s$ となり、同じ計算による準同型写像になります。 $U(q)$ が準同型 $q$ の等化器である場合、全単射 $\varphi$ と $\varphi \circ q = e$ は準同型です。したがって、$U$ は $U$ 分割ペアのコイコライザーを作成し、$U$ は @thm:mnd-beck によってモナディックになります。
:::

::: solution exr:mnd-comonad-product
カウント法、$\varepsilon_{T(X)}(\delta_X(x, a)) = \varepsilon_{T(X)}((x, a), a) = (x, a)$、および $T(\varepsilon_X)((x, a), a) = (\varepsilon_X(x, a), a) = (x, a)$ の場合。結合法則の場合、$T(\delta_X) \circ \delta_X$ と $\delta_{T(X)} \circ \delta_X$ の両方が $(x, a)$ を $(((x, a), a), a)$ に送信します。

$c(x) = (c_1(x), \varphi(x))$と書きます。カウント法では $c_1(x) = x$ となっているため、マップ $\varphi \colon X \to A$ の場合は $c(x) = (x, \varphi(x))$ となります。両側が $x$ を $((x, \varphi(x)), \varphi(x))$ に送信するため、結合法則が各 $\varphi$ に当てはまります。

$\Sigma \colon \mathsf{Set}/A \to \mathsf{Set}$ がマップ $p \colon Y \to A$ を $Y$ に送信し、$R(X)$ を投影 $X \times A \to A$ にします。 $p$ から $R(X)$ までの $A$ 上のマップは、$(u, p)$ と $u \colon Y \to X$ のペア、つまり $\mathsf{Set}(\Sigma(p), X) \cong (\mathsf{Set}/A)(p, R(X))$ と $\Sigma \dashv R$ です。コモナド $\Sigma R$ は、投影をカウント単位として $X$ を $X \times A$ に送信します。
:::

::: solution exr:mnd-from-adjunction
$\delta_Y = F(\eta_{G(Y)})$ にしましょう。 $G(h)$ における $\eta$ の自然性は $\eta_{G(Y')} \circ G(h) = G F G(h) \circ \eta_{G(Y)}$ となり、$F$ を適用すると $\delta$ が自然であることがわかります。最初のカウント法則 $\varepsilon_{F G(Y)} \circ F(\eta_{G(Y)}) = 1$ は、$X = G(Y)$ における最初の三角形恒等式です。 2 番目は、2 番目の三角形恒等式による $F G(\varepsilon_Y) \circ F(\eta_{G(Y)}) = F(G(\varepsilon_Y) \circ \eta_{G(Y)}) = 1$ です。共結合法則の場合、射 $\eta_{G(Y)}$ における $\eta$ の自然性は $G F(\eta_{G(Y)}) \circ \eta_{G(Y)} = \eta_{G F G(Y)} \circ \eta_{G(Y)}$ を与えます。 $F$ を適用すると $F G(\delta_Y) \circ \delta_Y = \delta_{F G(Y)} \circ \delta_Y$ になります。

自由モノイド付加の場合、$F G(M) = U(M)^\ast$ は $M$ の要素上の自由モノイドです。カウント単位 $\varepsilon_M$ は単語を乗算し、$\delta_M = F(\eta_{U(M)})$ は各文字 $(m)$ を 1 文字の単語 $((m))$ に置き換えます。したがって、$\delta_M((m_1)(m_2)) = ((m_1))((m_2))$、文字が長さ $1$ の単語である長さ $2$ の単語。
:::

::: solution exr:mnd-list-monoids
1 つの要素の積がその要素であるため、単位の法則が成り立ちます。 $L = [w_1, \dots, w_k]$ をリストのリストとする。 $a(\mu_M(L))$ は、$w_i$ を連結した結果になります。帰納法による結合法則から導かれる一般結合法則によれば、これは積 $a(w_i)$ の積に等しく、空のリストが単位に寄与します。それが$a(T(a)(L))$です。つまり、$(M, a)$ は代数です。

モノイドから開始すると、代数は同じモノイドである $a([\,]) = e$ と $a([x, y]) = x y$ を返します。代数から出発して、モノイドは積を取る写像を与えます。これは、@thm:mnd-list-monoids の証明により $a$ になります。その証明の射のマッチングにより、$M$ を $(M, a)$ に、$h$ を $h$ に送る関手 $\mathsf{Mon} \to \mathsf{Set}^T$ は、圏の同型です。 $K(M) = (U(M), U(\varepsilon_M))$ と $U(\varepsilon_M)$ はリストを乗算するため、これは比較関数です。
:::

::: solution exr:mnd-initial-terminal
$\varphi(h) = G(h) \circ \eta_X$ を付属語の全単射 $\mathcal{D}(F(X), Y) \to \mathcal{C}(X, G(Y))$ とし、その逆を $f \mapsto \varepsilon_Y \circ F(f)$ とします。したがって、各ホームセットでは $L$ は $\varphi^{-1}$ になります。 $L(\eta_X) = \varepsilon_{F(X)} \circ F(\eta_X) = 1$ 以降、アイデンティティをアイデンティティに送信します。 $f \colon X \to T(Y)$ および $g \colon Y \to T(Z)$ の場合、$\varepsilon_{F(Z)}$ および $F(g)$ での $\varepsilon$ の自然性は次のようになります。
$$ L(g \circ_T f) = \varepsilon_{F(Z)} \circ F G(\varepsilon_{F(Z)}) \circ F G F(g) \circ F(f) = \varepsilon_{F(Z)} \circ F(g) \circ \varepsilon_{F(Y)} \circ F(f) = L(g) \circ L(f) . $$
次に、三角形恒等式による $G(L(f)) = G(\varepsilon_{F(Y)}) \circ G F(f) = \mu_Y \circ T(f) = G_T(f)$、および $L(F_T(f)) = \varepsilon_{F(Y)} \circ F(\eta_Y) \circ F(f) = F(f)$。

$L'$ をそのような関数のもう 1 つとします。続いて$L'(X) = L'(F_T(X)) = F(X)$。 $f \colon X \to T(Y)$ の場合、射 $L'(f) \colon F(X) \to F(Y)$ は、$\eta$ の自然性により、$\varphi(L'(f)) = G_T(f) \circ \eta_X = \mu_Y \circ \eta_{T(Y)} \circ f = f$ を持ちます。 $\varphi$ は全単射なので、$L'(f) = \varphi^{-1}(f) = L(f)$。

ホムセットでは$L$は$\varphi^{-1}$なので完全に忠実です。そのイメージは、オブジェクト $F(X)$ の $\mathcal{D}$ の完全なサブカテゴリにあり、それぞれのオブジェクトに到達します。したがって、$L$ は、@thm:eqv-criterion によるこのサブカテゴリと同等です。
:::

::: solution exr:mnd-beck
$\mathcal{C}$ の $f, g \colon (A, \alpha) \to (B, b)$ とスプリット コイコライザー $e$、$s$、$t$ を $G = U^T$ とします。 $c = e \circ b \circ T(s)$を入れてください。 $s \circ e = g \circ t$、方程式 $b \circ T(g) = g \circ \alpha$、次に $e \circ g = e \circ f$、方程式 $f \circ \alpha = b \circ T(f)$、$f \circ t = 1$ を使用すると、次のようになります。
$$ c \circ T(e) = e \circ b \circ T(g) \circ T(t) = e \circ g \circ \alpha \circ T(t) = e \circ f \circ \alpha \circ T(t) = e \circ b \circ T(f \circ t) = e \circ b . $$
単位則は $c \circ \eta_C = e \circ b \circ \eta_B \circ s = e \circ s = 1$ です。結合法則の場合、$T(T(e))$ は分割エピモフィズムであり、$c \circ \mu_C$ と $c \circ T(c)$ の両方は、方程式 $c \circ T(e) = e \circ b$ と $(B, b)$ の法則により、その後に $e \circ b \circ T(b)$ を与えます。したがって、$(C, c)$ は代数であり、$e$ は代数の射です。 $T(e)$ はエピモーフィズムであるため、そのような構造は $c$ のみです。

$h \colon (B, b) \to (Z, z)$ を $h \circ f = h \circ g$ の代数の射とします。 $\mathcal{C}$、$h = k \circ e$と$k = h \circ s$。次に、$k \circ c \circ T(e) = h \circ b = z \circ T(h) = z \circ T(k) \circ T(e)$、そして $T(e)$ をキャンセルすると、$k$ が代数の射であることがわかります。したがって、$e$ は $\mathcal{C}^T$ のコイコライザーです。代数 $q \colon (B, b) \to (Y, y)$ の射が $U^T(q)$ を等化器とする場合、$\varphi \colon Y \to C$ を $\varphi \circ q = e$ との同型とする。この場合、$q$ は分割エピモフィズムであり、同じキャンセルにより、$\varphi$ は代数の射であることがわかります。したがって、$q$ は $\mathcal{C}^T$ のコイコライザーです。したがって、$U^T$ は $U^T$ 分割ペアのコイコライザーを作成します。

モナディック $G = U^T \circ K$ の場合、$\mathcal{D}$ 内の $G$ 分割ペア $f, g$ は、$U^T$ 分割ペア $K(f), K(g)$ を与えます。作成された等化器 $q \colon K(B) \to (C, c)$ は、射 $q' \colon B \to Y$ の $K(q')$ と同型です。これは、$K$ が完全で [[本質的に全射関数器|本質的に全射]] であるためです。この場合、等価性は等化器を反映するため、$q'$ は等化器であり、$G(q')$ は $e$ と同型です。 $U^T$ と $K$ が反映するのと同様に、$G$ もこれらのイコライザーを反映します。
:::

::: solution exr:mnd-chaus
セット $\widehat{A}$ は $\beta X$ と $\widehat{A} \cap \widehat{B} = \widehat{A \cap B}$ をカバーするため、これらが基礎となります。 $\mathcal{U} \ne \mathcal{V}$ の場合、$X \setminus A \in \mathcal{V}$ を伴う $A \in \mathcal{U}$ があり、$\widehat{A}$ と $\widehat{X \setminus A}$ は互いに素な近傍です。つまり、$\beta X$ はハウスドルフです。基本セット $\widehat{A_i}$ が有限サブカバーなしで $\beta X$ をカバーすると仮定します。次に、セット $X \setminus A_i$ の各有限交差は空ではないため、これらのセットはフィルター ベースを形成し、これは $\mathcal{U}$ と @thm:club-ultrafilter-exists のウルトラフィルターにあります。この $\mathcal{U}$ は $\widehat{A_i}$ には存在せず、矛盾しています。なので$\beta X$はコンパクトです。

$f \colon X \to K$ を $K$ でコンパクトハウスドルフにし、$\bar f(\mathcal{U}) = \lim f(\mathcal{U})$ を置きます。続いて$\bar f(\eta_X(x)) = f(x)$。連続性を保つために、$V$ を $\bar f(\mathcal{U}) \in V$ でオープンにします。 $K$がレギュラーなので、$\bar f(\mathcal{U}) \in W$と$\overline{W} \subseteq V$の空いている$W$があります。次に$A = f^{-1}(W) \in \mathcal{U}$。各 $\mathcal{U}' \in \widehat{A}$ について、閉集合 $\overline{W}$ は $f(\mathcal{U}')$ 内にあるため、$\lim f(\mathcal{U}') \in \overline{W} \subseteq V$ になります。ということで$\widehat{A} \subseteq \bar f^{-1}(V)$。空ではない各基本セット $\widehat{A}$ には主限外フィルターが含まれているため、$\eta_X(X)$ は密であり、それに同意するハウスドルフ空間への 2 つの連続マップは等しいです。したがって、$\eta_X$ はユニバーサル矢印であり、$X \mapsto \beta X$ は忘却関手 (@thm:adj-universal-arrows) に隣接したままになります。

モナドは、$X$ をユニット $\eta_X$ とともにセット $\beta X$ に送信します。 $K$ のカウントは単位を拡張するため、$\mathcal{U} \mapsto \lim \mathcal{U}$ となり、$\mu_X(\mathfrak{U})$ は $\beta X$ の $\mathfrak{U}$ の制限になります。 $\mathcal{V} = \{A : \widehat{A} \in \mathfrak{U}\}$にしましょう。 $\mathcal{V}$ の基本的な近傍は、$A \in \mathcal{V}$ を含む $\widehat{A}$ であり、それらは $\mathfrak{U}$ にあります。したがって、$\mathfrak{U}$ は $\mathcal{V}$ に収束し、$\mu_X$ はウルトラフィルター モナドの乗算です。有限集合 $X$ では、空間 $\beta X$ は離散トポロジーの $X$ であるため、モナドは全単射 $\eta_X$ までの恒等モナドです。
:::

::: solution exr:mnd-manes
集合 $\varnothing$ と $X$ は閉じており、閉じた集合の交差部分は閉じられます。 $A \cup B \in \mathcal{U}$ の場合は、$A \in \mathcal{U}$ または $B \in \mathcal{U}$、つまり、$A$ と $B$ が閉じている場合は、$a(\mathcal{U}) \in A \cup B$ になります。したがって、閉集合はトポロジを形成します。

$c(A) = \{a(\mathcal{U}) : A \in \mathcal{U}\}$ にしましょう。これには主要な限外フィルターによる $A$ が含まれており、$A$ を含む各閉セットには $c(A)$ が含まれます。 $c(A)$ が閉じていることを示します。 $c(A) \in \mathcal{U}$にしましょう。 $B \in \mathcal{U}$ の場合、セット $B \cap c(A)$ は空ではないため、$\beta X$ のセット $S_B = \widehat{A} \cap a^{-1}(B)$ は空ではありません。セット $S_B$ は有限交差の下で閉じているため、$\beta X$ 上の限外フィルター $\mathfrak{U}$ 内にあります。次に、$\beta a(\mathfrak{U}) \supseteq \mathcal{U}$、つまり $\beta a(\mathfrak{U}) = \mathcal{U}$、そして $\widehat{A} \in \mathfrak{U}$ から $A \in \mu_X(\mathfrak{U})$ になります。結合法則により、$a(\mathcal{U}) = a(\mu_X(\mathfrak{U})) \in c(A)$。したがって、$c(A)$ は $A$ のクロージャです。

$a(\mathcal{U}) = x$ と $O$ が $x$ を含む開集合である場合、$X \setminus O$ は閉じていて $a(\mathcal{U})$ を含まないため、$X \setminus O \notin \mathcal{U}$ と $O \in \mathcal{U}$ になります。したがって、$\mathcal{U}$ は $a(\mathcal{U})$ に収束します。逆に、$\mathcal{U}$ が $x$ に収束するとします。次に、各 $B \in \mathcal{U}$ の $x \in c(B)$ となるため、$B \in \mathcal{U}$ のセット $\widehat{B} \cap a^{-1}(\{x\})$ は空ではなく、限外フィルター $\mathfrak{U}$ 内にあります。次に、$\beta a(\mathfrak{U}) = \eta_X(x)$ と $\mu_X(\mathfrak{U}) = \mathcal{U}$、つまり結合法則により $a(\mathcal{U}) = a(\eta_X(x)) = x$ になります。したがって、各限外フィルターは正確に $a(\mathcal{U})$ の点に収束します。 @thm:fil-compact-ultrafiltersによりスペースがコンパクトになります。 2 つの限界を持つフィルターは 2 つの限界を持つウルトラフィルター内にあるため、空間は @thm:fil-closure-filters によるハウスドルフになります。

コンパクトなハウスドルフ空間では、$A$ を含むウルトラフィルターが @thm:fil-closure-filters と @lem:fil-ultra-cluster によって $x$ に収束するとき、ちょうど $x \in \overline{A}$ になります。したがって、閉集合は $\lim$ によって決定され、トポロジは一意になります。最後に、$f \colon (X, a) \to (Y, b)$ を代数の射とし、$B \subseteq Y$ を閉じます。 $f^{-1}(B) \in \mathcal{U}$なら$B \in \beta f(\mathcal{U})$、つまり$f(a(\mathcal{U})) = b(\beta f(\mathcal{U})) \in B$。したがって、$f^{-1}(B)$ は閉じており、$f$ は連続です。
:::

::: solution exr:mnd-moggi
$i_x(y) = (x, y)$と書くと$t(x, w) = T(i_x)(w)$になります。 $g \colon Y \to Y'$、$(1 \times g) \circ i_x = i_x \circ g$の場合は$T(1 \times g)(t(x, w)) = t(x, T(g)(w))$。 $h \colon X \to X'$、$(h \times 1) \circ i_x = i_{h(x)}$の場合は$T(h \times 1)(t(x, w)) = t(h(x), w)$。 $\eta$、$t(x, \eta_Y(y)) = \eta(i_x(y)) = \eta(x, y)$の性質により。 $\mu$、$t(x, \mu_Y(W)) = \mu(T(T(i_x))(W))$の性質により。公理の反対側、$(x, W)$ における $\mu \circ T(t) \circ t_{X, T(Y)}$ は、$\mu(T(t(x, -))(W)) = \mu(T(T(i_x))(W))$ です。

$t'_{1, Y}(\ast, w) = T(i_\ast)(w)$ では、$X$ では $t'$ が自然になります。 $x \in X$ の場合は、$p_x \colon \{\ast\} \to X$ が $x$ を選択します。 $p_x$ での自然性は $t'(x, w) = T(p_x \times 1)(T(i_\ast)(w)) = T(i_x)(w)$ になります。

$m \colon X \to T(Y)$ および $f \colon X \times Y \to T(Z)$ の場合、プログラム `do let y ← m x; f x y` はマップを意味します
$$ x \mapsto \mu_Z\bigl(T(f)(t(x, m(x)))\bigr) . $$
強度によってコンテキスト $x$ が計算 $m(x)$ に組み込まれるため、$f$ は $x$ と $y$ の両方を使用できます。リストモナドの場合、$m(x)$ のエントリ $y$ のリスト $f(x, y)$ を連結したものになります。
:::

::: solution exr:mnd-compute
`Algebras(Power{}, 3)` は $6$ マップを返します。 @prop:mnd-power-set-algebras により、$\{0, 1, 2\}$ 上の代数は $a = \sup$ との完全な格子になります。 $3$ 要素上の格子には最小要素 $\sup \varnothing$ と最大要素 $\sup X$ があり、3 番目の要素がそれらの間にあるため、チェーンになります。 $3$ 名前付き要素のチェーンは $3! = 6$ オーダーです。おそらくモナドには、基点の選択ごとに 1 つずつ、$3$ 代数があります。モナド $\mathbb{Z}/3 \times -$ には、準同型 $\mathbb{Z}/3 \to S_3$ ごとに 1 つずつ、$3$ 代数があります。自明な 1 つと、$1$ を $3$ サイクルに送信する 2 つです。
:::

::: solution exr:mnd-lean
Mathlib は、関手 `F ⋙ G`、単位 `adj.unit`、および `F.obj X` の単位に適用される乗算 `G` を使用して `adj.toMonad` を構築します。したがって、どちらのステートメントも定義上当てはまります。

```lean
import Mathlib.CategoryTheory.Monad.Adjunction
open CategoryTheory

example {C D : Type*} [Category C] [Category D] {F : C ⥤ D} {G : D ⥤ C}
    (adj : F ⊣ G) (X : C) : adj.toMonad.obj X = G.obj (F.obj X) :=
  rfl

example {C D : Type*} [Category C] [Category D] {F : C ⥤ D} {G : D ⥤ C}
    (adj : F ⊣ G) (X : C) :
    adj.toMonad.μ.app X = G.map (adj.counit.app (F.obj X)) :=
  rfl
```
:::
