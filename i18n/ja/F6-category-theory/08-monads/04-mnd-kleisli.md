---
title: クライスリとアイレンバーグ・ムーアのカテゴリー
---

各付加はモナドを与えます。このセクションは前に戻ります。各モナドは 1 つの付属物から、実際には 2 つの付属物から生じます。 Kleisli カテゴリは自由代数のみを使用し、Eilenberg-Moore カテゴリはすべての代数を使用します。特定のモナドの付加物の中で、これら 2 つは最小かつ最大です。

## クライスリの圏

::: definition def:mnd-kleisli (クライスリのカテゴリー)
$(T, \eta, \mu)$ を $\mathcal{C}$ 上のモナドとします。 **Kleisli カテゴリ** $\mathcal{C}_T$ には、$\mathcal{C}$ のオブジェクトがあります。 $\mathcal{C}_T$ の射 $X \to Y$ は、$\mathcal{C}$ の射 $f \colon X \to T(Y)$ です。 $f \colon X \to T(Y)$と$g \colon Y \to T(Z)$の合成は
$$ g \circ_T f = \mu_Z \circ T(g) \circ f , $$
$X$ のアイデンティティは $\eta_X$ です。
:::

::: lean def:mnd-kleisli
:::

圏の法則はモナドの法則に従います。 $f \colon X \to T(Y)$ の場合、$\eta$ の自然性と左単位則により $f \circ_T \eta_X = \mu_Y \circ T(f) \circ \eta_X = \mu_Y \circ \eta_{T(Y)} \circ f = f$ が得られます。正しい単位の法則により、$\eta_Y \circ_T f = \mu_Y \circ T(\eta_Y) \circ f = f$ が得られます。 $h \colon Z \to T(W)$ の場合、$\mu$ の自然性と結合法則により、
$$ h \circ_T (g \circ_T f) = \mu_W \circ \mu_{T(W)} \circ T(T(h)) \circ T(g) \circ f = \mu_W \circ T(\mu_W \circ T(h) \circ g) \circ f = (h \circ_T g) \circ_T f . $$

3 つの例が続きます。それぞれにおいて、クライスリ射は効果のあるマップです。失敗する場合もあれば、複数の値を持つ場合もあれば、値のリストを持つ場合もあります。

::: proposition prop:mnd-maybe-partial (クライスリ射としての部分関数)
おそらくモナドの Kleisli 圏は、集合と部分関数の圏 $\mathsf{Par}$ と同型です。関手はオブジェクト上の単位であり、$x$ で定義された部分関数として $f \colon X \to Y + 1$ を $f(x) \ne \ast$ で読み取ります。
:::

::: proof
$X$ から $Y$ までの各部分関数は、正確に 1 つのマップ $X \to Y + 1$ から得られるため、関手は各オムセットの全単射になります。アイデンティティ $\eta_X$ は包含 $X \to X + 1$ であり、どこでも定義されています。 $f \colon X \to Y + 1$ と $g \colon Y \to Z + 1$ にしましょう。マップ $T(g)$ は、$Y$ 上の $g$ であり、$\ast$ を外側の新しいポイントに送信し、$\mu_Z$ は 2 つの新しいポイントをマージします。したがって、$(g \circ_T f)(x)$ は、$f(x) \in Y$ の場合は $g(f(x))$、$f(x) = \ast$ の場合は $\ast$ になります。これは部分関数の複合です。$f$ が $x$ で定義され、$g$ が $f(x)$ で定義される場合、$x$ で定義されます。
:::

::: lean prop:mnd-maybe-partial
:::

@fig:mnd-kleisli は、この方法で部分関数の 1 つの合成を計算します。

::: figure fig:mnd-kleisli {fig=f6-mnd-kleisli width=0.95}
$X = \{0, 1, 2, 3\}$ 上のおそらくモナドの 2 つの部分マップの Kleisli 合成。左: $f \colon X \to X + 1$ は、$0, 1, 3$ を $1, 3, 0$ に、$2$ を新しいポイント $\star$ に送信し、$g \colon X \to X + 1$ は、$0, 2, 3$ を $2, 3, 1$ に、$1$ を $\star$ に送信します。マップ $T(g)$ は $g$ を $\star \mapsto \star$ だけ拡張し、$\mu$ は 2 つの新しいポイントをマージします。右: 複合 $\mu \circ T(g) \circ f$ は部分マップの複合です。 $4$ 点の $2$ で、$1 \mapsto 1$ と $3 \mapsto 2$ で定義されます。プログラムは両方の方法で合成を計算し、それらが一致することを確認します。 $X$ から $X + 1$ までのすべての $625$ マップ上の Kleisli カテゴリの恒等則と、そのうちの 2 つの間の $f$ の結合則をチェックします。
:::

他の 2 つの例は次のとおりです。

1. *関係。* マップ $f \colon X \to \mathcal{P}(Y)$ は、$X$ から $Y$ への [[関係]] $R_f = \{(x, y) : y \in f(x)\}$ です。 Kleisli コンポジットは $x$ を $\bigcup_{y \in f(x)} g(y)$ に送信します。したがって、一部の $y$ に $(x, y) \in R_f$ と $(y, z) \in R_g$ がある場合は、$z \in (g \circ_T f)(x)$ になります。これは関係の複合体であるため、力集合モナドのクライスリ圏は集合と関係の圏 $\mathsf{Rel}$ になります。
2. *リスト。* マップ $f \colon X \to Y^\ast$ は、各入力の値のリストを提供します。コンポジットは、$g$ を $f(x)$ の各エントリに適用し、リストを連結します。 $f(1) = [2, 3]$、$g(2) = [5]$、および $g(3) = [6, 7]$ の場合、コンポジットは $1$ を $[5, 6, 7]$ に送信します。

パッケージ `monad` は、@alg:mnd-kleisli によってクライスリ射を合成します。

::: algorithm alg:mnd-kleisli (有限集合上のクライスリ合成)
1. $T(g) \colon T(Y) \to T(T(Z))$のテーブルと$\mu_Z$のテーブルを計算します
2. 各$x \in X$
3. | $h(x) = \mu_Z(T(g)(f(x)))$させてください
4. $h$を返す
:::

::: lean alg:mnd-kleisli
:::

コストは、ステップ 1 の表の後の $O(|X|)$ ステップであり、コストは $O(|T(Y)| + |T(T(Z))|)$ です。ここがループです。

```go file=examples/F6/monad/monad.go region=kleisli
Tg := T.Map(g, T.Size(k)) // T(g): T(Y) → T(T(Z))
mu := T.Mult(k)           // μ: T(T(Z)) → T(Z)
h := make([]int, len(f))
for x, y := range f {
    h[x] = mu[Tg[y]]
}
```

## アイレンバーグ・ムーア圏

::: definition def:mnd-eilenberg-moore (アイレンバーグ・ムーアカテゴリー)
$T$ を $\mathcal{C}$ 上のモナドとします。 **アイレンバーグ・ムーア カテゴリ** $\mathcal{C}^T$ は、そのオブジェクトとして $T$ の代数を持ち、その射として代数の射を持ちます。忘却関手 $U^T \colon \mathcal{C}^T \to \mathcal{C}$ は $(X, a)$ を $X$ に送信します。
:::

::: lean def:mnd-eilenberg-moore
:::

@sec:mnd-algebras により、リスト モナドのアイレンバーグ・ムーア圏は $\mathsf{Mon}$ であり、おそらくモナドのそれは尖った集合の圏です。べき乗集合モナドのそれは、最小上限を保持する完全な格子と写像の圏です。

::: theorem thm:mnd-eilenberg-moore (すべてのモナドは付属語から来ます)
$T$ を $\mathcal{C}$ 上のモナドとします。

1. $F^T(X) = (T(X), \mu_X)$ および $F^T(f) = T(f)$ を持つ関手 $F^T \colon \mathcal{C} \to \mathcal{C}^T$ は、$U^T$ に左随伴されます。ユニットは $\eta$、$(Y, b)$ のカウントユニットは $b$、$F^T \dashv U^T$ のモナドは $T$ です。
2. $F_T(X) = X$ および $F_T(f) = \eta_Y \circ f$ を持つ関手 $F_T \colon \mathcal{C} \to \mathcal{C}_T$ は、$G_T(Y) = T(Y)$ および $G_T(g) = \mu_Z \circ T(g)$ を持つ $G_T \colon \mathcal{C}_T \to \mathcal{C}$ に隣接したままになります。 $F_T \dashv G_T$ のモナドは $T$ です。
:::

::: proof
1. $(T(X), \mu_X)$ のペアは @sec:mnd-algebras の自由代数であり、$T(f)$ は代数の射です。結合法則 $b \circ \mu_Y = b \circ T(b)$ は、$b \colon (T(Y), \mu_Y) \to (Y, b)$ が代数の射であると述べています。代数 $h \colon (Y, b) \to (Y', b')$ の射の場合、係数の自然性は $h \circ b = b' \circ T(h)$ であり、これが定義です。三角形の恒等式は $\mu_X \circ T(\eta_X) = 1$ と $b \circ \eta_Y = 1$、右単位法則と代数の単位法則です。 @thm:adj-unit-counit さんによると、これは付属品です。そのモナドは $U^T F^T = T$ で、単位 $\eta$ と乗算 $U^T(\mu_X) = \mu_X$ を持ちます。
2. 関手 $F_T$ は、単位則と $\eta$ の自然性により $F_T(g) \circ_T F_T(f) = \mu \circ T(\eta) \circ T(g) \circ \eta \circ f = \eta \circ g \circ f$ 以降、合成を保存します。関手 $G_T$ は、結合法則と $\mu$ の自然性により、$G_T(g \circ_T f) = \mu \circ T(\mu) \circ T(T(g)) \circ T(f) = \mu \circ T(g) \circ \mu \circ T(f)$ 以降の合成を保存します。 $F_T(1_X) = \eta_X$ と $G_T(\eta_X) = \mu_X \circ T(\eta_X) = 1$ なので、両方とも ID を保持します。ホム集合 $\mathcal{C}_T(F_T(X), Y)$ と $\mathcal{C}(X, G_T(Y))$ は両方とも射の集合 $X \to T(Y)$ です。単位とカウントに関しては、単位は $\eta_X$、$Y$ のカウントは $1_{T(Y)}$ となり、クライスリ射では $T(Y) \to Y$ と読み取られます。三角形のアイデンティティは $1_{T(X)} \circ_T (\eta_{T(X)} \circ \eta_X) = \eta_X$ および $\mu_Y \circ \eta_{T(Y)} = 1$ です。 $g \colon Y \to T(Y')$ の場合、カウント単位の自然性は $\mu_{Y'} \circ T(g) = \mu_{Y'} \circ \eta_{T(Y')} \circ \mu_{Y'} \circ T(g)$ となります。これは左単位則です。最後は$G_T F_T(f) = \mu_Y \circ T(\eta_Y) \circ T(f) = T(f)$と$G_T(1_{T(X)}) = \mu_X$。
:::

::: lean thm:mnd-eilenberg-moore
:::

## クライスリは初期、アイレンバーグ・ムーアは終端

$\mathcal{C}$ 上のモナド $T$ を修正します。モナドが $T$ である $F \colon \mathcal{C} \to \mathcal{D}$ を伴うすべての付属語 $F \dashv G$ を考えてみましょう。 @thm:mnd-eilenberg-moore はそのうちの 2 つを示し、@fig:mnd-adjunctions はそれらが他のものとどのように比較されるかを示します。

::: figure fig:mnd-adjunctions {fig=f6-mnd-adjunctions width=0.85}
Kleisli 付加、Eilenberg-Moore 付加、および同じモナド $T$ を持つ付加 $F \dashv G$ を 2 つの比較関手で結合したもの。 3 つの付加関数 $F_T \dashv G_T$、$F \dashv G$、および $F^T \dashv U^T$ はすべて、$\mathcal{C}$ 上のモナド $T$ を持ちます。比較関手 $L$ は、Kleisli カテゴリ $\mathcal{C}_T$ から $\mathcal{D}$ に、比較関手 $K$ は、$\mathcal{D}$ から Ailenberg-Moore カテゴリ $\mathcal{C}^T$ に変わります。 $L \circ F_T = F$、$G \circ L = G_T$、$K \circ F = F^T$、$U^T \circ K = G$を満たします。プログラムは、すべてのオブジェクトと最大 $3$ 点を持つセット間の射について、$\mathcal{D}$ が尖った集合のカテゴリであるおそらくモナドについてこれら 4 つの方程式をチェックします。
:::

::: theorem thm:mnd-initial-terminal (Kleisli is initial and Eilenberg-Moore is terminal) {lean="none: this library has the comparison functor, but not its uniqueness and not the functor from the Kleisli category"}
$F \dashv G$ をユニット $\eta$、カユニット $\varepsilon$、およびモナド $T$ の付加物とし、$F \colon \mathcal{C} \to \mathcal{D}$ とします。

1. $U^T \circ K = G$ および $K \circ F = F^T$ を持つ関手 $K \colon \mathcal{D} \to \mathcal{C}^T$ が 1 つだけあります。 $K(Y) = (G(Y), G(\varepsilon_Y))$と$K(h) = G(h)$です。
2. $G \circ L = G_T$ および $L \circ F_T = F$ を持つ関手 $L \colon \mathcal{C}_T \to \mathcal{D}$ が 1 つだけあります。 $f \colon X \to T(Y)$用は$L(X) = F(X)$と$L(f) = \varepsilon_{F(Y)} \circ F(f)$です。
:::

関手 $K$ は、付加関数の **比較関手** です。

::: proof
パート 1 を証明し、パート 2 は @exr:mnd-initial-terminal です。まず、$K(Y)$ は代数です。単位則 $G(\varepsilon_Y) \circ \eta_{G(Y)} = 1$ は三角形恒等式です。射 $\varepsilon_Y$ における $\varepsilon$ の自然性は、$\varepsilon_Y \circ \varepsilon_{F G(Y)} = \varepsilon_Y \circ F G(\varepsilon_Y)$ を与えます。 $G$ を適用すると結合法則が得られます
$$ G(\varepsilon_Y) \circ \mu_{G(Y)} = G(\varepsilon_Y) \circ T(G(\varepsilon_Y)) . $$
$h \colon Y \to Y'$ の場合、$h$ における $\varepsilon$ の自然性は $G(h) \circ G(\varepsilon_Y) = G(\varepsilon_{Y'}) \circ T(G(h))$ を与えるため、$G(h)$ は代数の射です。したがって、$K$ は関手であり、$U^T \circ K = G$ です。 $K(F(X)) = (T(X), G(\varepsilon_{F(X)})) = (T(X), \mu_X) = F^T(X)$、$K(F(f)) = T(f)$もあります。

一意性を高めるために、$K'$ を 2 つのプロパティを持つ関手とします。次に、$K'(h) = G(h)$、および一部の構造マップ $b$ の $K'(Y) = (G(Y), b)$。関手 $K'$ は、$K' F = F^T$ 以降、$\varepsilon_Y \colon F(G(Y)) \to Y$ を代数 $G(\varepsilon_Y) \colon (T(G(Y)), \mu_{G(Y)}) \to (G(Y), b)$ の射に送信します。つまり$G(\varepsilon_Y) \circ \mu_{G(Y)} = b \circ T(G(\varepsilon_Y))$。右側の$T(\eta_{G(Y)})$で両側を構成します。左側は右単位則により$G(\varepsilon_Y)$となります。右辺は三角形恒等式により$b \circ T(G(\varepsilon_Y) \circ \eta_{G(Y)}) = b$となります。つまり、$b = G(\varepsilon_Y)$と$K' = K$です。
:::

3 つの例が続きます。

1. 自由モノイド付加の場合、$K(M)$ は、リストを乗算するマップを含む $M$ のセットです。 @thm:mnd-list-monoids により、$K \colon \mathsf{Mon} \to \mathsf{Set}^T$ はカテゴリの同型です。
2. @sec:mnd-definition の尖った集合の場合、$K(Y, y_0)$ はおそらく $a(\ast) = y_0$ を伴う代数です。ここでも、$K$ は同型写像です。ここで、$L$ は部分関数 $X \to Y$ をマップ $X + 1 \to Y + 1$ に送信し、マップ $X + 1 \to Y + 1$ は $\ast$ と未定義の点を $\ast$ に送信します。
3. $\mathsf{Top}$ 上の $D \dashv U$ の場合、モナドがアイデンティティです。集合 $X$ 上の唯一の代数は $(X, 1_X)$ なので、$\mathsf{Set}^T = \mathsf{Set}$ と $K = U$ です。この $K$ は完全ではありません。$\{0, 1\}$ 上の不連続空間から不連続空間へのアイデンティティ マップは連続していません。したがって、$K$ は等価 (@thm:eqv-criterion) ではありません。

::: check chk:mnd-kleisli
1. べき集合モナドのクライスリ圏において、関係としての $X$ の恒等射は何ですか?
2. リストモナドの場合は、$\mathbb{N}$ 上の $f(x) = [x, x]$ と $g(x) = [x, x + 1]$ とします。 $(g \circ_T f)(0)$ と $(f \circ_T g)(0)$ を計算します。
3. 自由群付加の場合、群 $G$ の代数 $K(G)$ は何ですか?
:::
