---
title: モナドとコモナド
---

このセクションでは、任意のカテゴリのモナドとその双対であるコモナドを定義します。ポセットでは、モナドはクロージャ演算子です。各付加はモナドを与え、自由モノイド付加はリストモナドを与えます。

## 定義

::: definition def:mnd-monad (モナド)
$\mathcal{C}$ をカテゴリとします。 $\mathcal{C}$ の **モナド** は、関手 $T \colon \mathcal{C} \to \mathcal{C}$ と 2 つの自然変換 $\eta \colon 1_{\mathcal{C}} \Rightarrow T$ および $\mu \colon T \circ T \Rightarrow T$ のトリプル $(T, \eta, \mu)$ であり、各オブジェクトに対して $X$ となります。
$$ \mu_X \circ T(\mu_X) = \mu_X \circ \mu_{T(X)} , \qquad \mu_X \circ \eta_{T(X)} = 1_{T(X)} = \mu_X \circ T(\eta_X) . $$
変換 $\eta$ は単位であり、$\mu$ は乗算です。最初の方程式は結合法則で、他の 2 つは単位法則です。
:::

::: lean def:mnd-monad
:::

モナドは 2 つの [[自然変換|自然変換]] を持つ [[関数]] $T$ であり、法則は $T(T(T(X)))$ と $T(X)$ の射を比較します。 @fig:mnd-laws はリストの法則を追跡します。

::: figure fig:mnd-laws {fig=f6-mnd-laws width=0.95}
$X = \{a, b\}$ のリスト モナドについてトレースされたモナドの単位法則と結合法則。左: ユニット法は $\mu \circ \eta_T = 1 = \mu \circ T(\eta)$、リストでは $[a, b]$。ユニット $\eta_T$ はリスト全体をラップし、$T(\eta)$ は各文字をラップし、$\mu$ は両方を $[a, b]$ にフラット化します。右: リストのリスト上の結合法則 $\mu \circ T(\mu) = \mu \circ \mu_T$。マップ $T(\mu)$ は各メンバーを平坦化し、$\mu_T$ は外側のレベルを平坦化し、両方のパスは $[a, b, a, b]$ を与えます。プログラムは、長さが最大 ​​$3$ の $15$ リストの単位則と、各レベルで最大 $2$ のメンバーを含むリストのリストの $3307$ リストの結合則をチェックします。
:::

3 つの例が続きます。

1. おそらく、@sec:mnd-examples の冪集合およびアクション モナドのリストは、$\mathsf{Set}$ 上のモナドです。
2. $\eta = 1$ と $\mu = 1$ の恒等関手は、どのカテゴリでも恒等モナドです。
3. $M$ を単位 $e$ の [[monoid]] とします。次に、$T(X) = M \times X$ と $\eta_X(x) = (e, x)$ および $\mu_X(m, (n, x)) = (mn, x)$ は、$\mathsf{Set}$ 上のモナドになります。モナドの法則は $M$ の法則です。グループ $M = G$ の場合、これはアクション モナドです。

パッケージ `monad` は、テーブルによる有限セットにモナドを格納します。 $n$ 要素を含むセットは $\{0, \dots, n - 1\}$ で、パッケージには $T(X)$ のサイズ、$\eta_X$ と $\mu_X$ のテーブル、および各マップ $f$ の $T(f)$ のテーブルがあります。 @alg:mnd-laws は 3 つの法則をチェックします。

::: algorithm alg:mnd-laws (有限集合におけるモナドの法則)
1. $t = |T(X)|$ とし、テーブル $\eta_X$、$\mu_X$、$\eta_{T(X)}$、$T(\eta_X)$、$\mu_{T(X)}$、$T(\mu_X)$ を計算します。
2. $T(X)$ の $t$ 要素上の $\mu_X \circ \eta_{T(X)} \ne 1$ の場合、停止: 左単位則は失敗します
3. $\mu_X \circ T(\eta_X) \ne 1$ の場合、停止: 正しい単位則が失敗します
4. $T(T(T(X)))$ 上で $\mu_X \circ T(\mu_X) \ne \mu_X \circ \mu_{T(X)}$ の場合、停止: 結合則は失敗します
5. trueを返す
:::

::: lean alg:mnd-laws
:::

ステップ 2 と 3 は $O(t)$ ステップを実行し、ステップ 4 は $O(|T(T(T(X)))|)$ ステップを実行します。 $2$ ポイント、$t = 4$ および $|T(T(T(X)))| = 2^{16}$ 上の冪集合モナドの場合。関数 `CheckLaws` は、小さなセット間のすべてのマップの自然性もチェックします。ここに3つの法律があります。

```go file=examples/F6/monad/monad.go region=laws
t := T.Size(n)
mu, eta := T.Mult(n), T.Unit(n)
if !equal(then(T.Unit(t), mu), identity(t)) { // μ ∘ η_T = 1
    return fmt.Errorf("monad: the left unit law fails on %d points", n)
}
if !equal(then(T.Map(eta, t), mu), identity(t)) { // μ ∘ T(η) = 1
    return fmt.Errorf("monad: the right unit law fails on %d points", n)
}
left := then(T.Map(mu, t), mu) // μ ∘ T(μ) on T(T(T(X)))
right := then(T.Mult(t), mu)   // μ ∘ μ_T on T(T(T(X)))
if !equal(left, right) {
    return fmt.Errorf("monad: the associative law fails on %d points", n)
}
```

## コモナド

矢印を逆にします。 $\mathcal{C}$ の **コモナド** は、関手 $T \colon \mathcal{C} \to \mathcal{C}$ と自然変換 $\varepsilon \colon T \Rightarrow 1_{\mathcal{C}}$ および $\delta \colon T \Rightarrow T \circ T$ のトリプル $(T, \varepsilon, \delta)$ です。
$$ T(\delta_X) \circ \delta_X = \delta_{T(X)} \circ \delta_X , \qquad \varepsilon_{T(X)} \circ \delta_X = 1_{T(X)} = T(\varepsilon_X) \circ \delta_X . $$
$\mathcal{C}$ のコモナドは、反対のカテゴリ $\mathcal{C}^{\mathrm{op}}$ のモナドです。 3 つの例が続きます。

1. $X$ 上のトポロジの内部は、$\mathrm{int}(A) \subseteq A$ および $\mathrm{int}(A) \subseteq \mathrm{int}(\mathrm{int}(A))$ 以降、$X$ のサブセットのポーズセット上のコモナドです。
2. $\mathsf{Top}$ では、$T(X)$ を離散トポロジの $X$ のセットとします。恒等マップ $T(X) \to X$ は連続であり、$\varepsilon_X$ です。マップ $\delta_X$ は $T(X)$ の正体です。
3. $\mathsf{Set}$ で、セットの $A$ を修正します。次に、$T(X) = X \times A$ と $\varepsilon_X(x, a) = x$ および $\delta_X(x, a) = ((x, a), a)$ はコモナドです。マップ $T(X) \to Y$ は、$A$ から値を読み取ることができるマップ $X \to Y$ です。

## ポーズ上のモナド

ポセット $P$ は、$x \le y$ (@def:cat-preorder) のとき、射 $x \to y$ を 1 つ持つ圏です。 $P$ のクロージャー演算子は、$x \le c(x)$ および $c(c(x)) = c(x)$ を含む単調マップ $c$ であることを思い出してください。

::: proposition prop:mnd-closure-operator (ポセットのモナドはクロージャ演算子です)
$P$ をポセットとします。 $P$ 上のモナドは、$x$ ごとに $x \le c(x)$ および $c(c(x)) \le c(x)$ を含むモノトーン マップ $c \colon P \to P$ と同じです。このようなマップは $c(c(x)) = c(x)$ を満たすため、閉包演算子です。
:::

::: proof
関手 $c \colon P \to P$ は、各ホムセットが最大 1 つの要素を持つため、$x \le y$ を $c(x) \le c(y)$ に送信するオブジェクト上のマップです。自然変換 $1 \Rightarrow c$ は射 $x \to c(x)$ の族であるため、すべての $x$ に対して $x \le c(x)$ のときに正確に存在し、一意になります。同じ端を持つ 2 つの射は等しいため、自然性平方は可換です。同様に、自然な変換 $c \circ c \Rightarrow c$ は、すべての $x$ が $c(c(x)) \le c(x)$ になるときに存在します。 3 つの法則は同じ端を持つ射間の方程式なので成り立ちます。最後に、要素 $c(x)$ での $x \le c(x)$ による $c(x) \le c(c(x))$、つまり $c(c(x)) = c(x)$。
:::

::: lean prop:mnd-closure-operator
:::

3 つの例が続きます。

1. $X$ を位相空間とする。ポセット $(\mathcal{P}(X), \subseteq)$ のクロージャー $A \mapsto \overline{A}$ は、$A \subseteq \overline{A}$ および $\overline{\overline{A}} = \overline{A}$ を満たします。有限和集合が保持されるため、単調になります (@thm:tsp-closure-axioms)。したがって、Kuratowski の各 [[kuratowski-closure-operator|closure演算子]] は、$\mathcal{P}(X)$ 上のモナドです。 @fig:mnd-closure は、$3$ ポイント上の 1 つを示します。
2. $G$ をグループとします。生成されるサブセット $A$ をサブグループ $\langle A \rangle$ に送信するマップは、$(\mathcal{P}(G), \subseteq)$ 上のモナドです。これは、サブセットとサブグループ間の [[galois-connection|Galois connection]] の閉包演算子です (@prop:adj-galois-closure)。
3. ポセット $(\mathbb{R}, \le)$ では、$x \le \lceil x \rceil$ および $\lceil \lceil x \rceil \rceil = \lceil x \rceil$ 以来、天井マップ $x \mapsto \lceil x \rceil$ はモナドです。

::: figure fig:mnd-closure {fig=f6-mnd-closure width=0.85}
$8$ サブセットのポセット上のモナドとして、$3$ 点上のトポロジーを閉じます。空間 $X = \{a, b, c\}$ には、開集合 $\varnothing$、$\{a\}$、$\{b\}$、$\{a, b\}$、および $X$ があるため、その閉集合は、$X$、$\{b, c\}$、$\{a, c\}$、$\{c\}$、および $\varnothing$ になります。サブセットのポセットはハッセ図によって描画され、閉じたセットが色で示され、破線の矢印が閉じていない各 $3$ セットからその閉包に向かって伸びています。単位は$A \subseteq \mathrm{cl}(A)$、乗算は$\mathrm{cl}(\mathrm{cl}(A)) \subseteq \mathrm{cl}(A)$です。プログラムは、$\mathrm{cl}$ がこれら 2 つの特性で単調であること、および代数、集合 $A$ と $\mathrm{cl}(A) \subseteq A$ が $5$ 閉集合であることをチェックします。
:::

## 付属語からのモナド

$F \dashv G$ を $F \colon \mathcal{C} \to \mathcal{D}$ および $G \colon \mathcal{D} \to \mathcal{C}$ の [[付属語]] とします。その [[adjunction-unit|unit]] は $\eta \colon 1 \Rightarrow G F$ で、その [[adjunction-count|count]] は $\varepsilon \colon F G \Rightarrow 1$ です。これらは [[triangle-identities|triangle identities]] $\varepsilon_{F(X)} \circ F(\eta_X) = 1$ および $G(\varepsilon_Y) \circ \eta_{G(Y)} = 1$ (@thm:adj-unit-counit) を満たします。

::: theorem thm:mnd-from-adjunction (付加物のモナド)
$F \dashv G$ をユニット $\eta$ およびユニット $\varepsilon$ の付属物とし、$F \colon \mathcal{C} \to \mathcal{D}$ とします。次に、単位 $\eta$ と乗算 $\mu_X = G(\varepsilon_{F(X)})$ を含む $T = G F$ は、$\mathcal{C}$ 上のモナドです。二重に、$\varepsilon$ および $\delta_Y = F(\eta_{G(Y)})$ というカユニットを持つ $F G$ は、$\mathcal{D}$ のコモナドです。
:::

::: proof
ファミリ $\mu_X = G(\varepsilon_{F(X)})$ は、$X$ では自然です。 $f \colon X \to X'$ の場合、射 $F(f)$ における $\varepsilon$ の自然性は $\varepsilon_{F(X')} \circ F G F(f) = F(f) \circ \varepsilon_{F(X)}$ を与えます。 $G$ を適用すると $\mu_{X'} \circ T(T(f)) = T(f) \circ \mu_X$ になります。

左の単位の法則は、$Y = F(X)$ の 2 番目の三角形恒等式です。
$$ \mu_X \circ \eta_{T(X)} = G(\varepsilon_{F(X)}) \circ \eta_{G(F(X))} = 1_{G(F(X))} . $$
正しい単位の法則は、最初の三角形恒等式に適用される $G$ です。
$$ \mu_X \circ T(\eta_X) = G(\varepsilon_{F(X)}) \circ G(F(\eta_X)) = G(\varepsilon_{F(X)} \circ F(\eta_X)) = 1 . $$
結合法則の場合、$\varepsilon$ の自然性を射 $\varepsilon_{F(X)} \colon F G F(X) \to F(X)$ に適用します。これにより、$\varepsilon_{F(X)} \circ F G(\varepsilon_{F(X)}) = \varepsilon_{F(X)} \circ \varepsilon_{F G F(X)}$ が得られます。 $G$ を適用すると、
$$ \mu_X \circ T(\mu_X) = G(\varepsilon_{F(X)}) \circ G(\varepsilon_{F G F(X)}) = \mu_X \circ \mu_{T(X)} . $$
コモナド部分は$\eta$と$\varepsilon$の役割を入れ替えた同じ証明で、それを@exr:mnd-from-adjunctionで書き出します。
:::

::: lean thm:mnd-from-adjunction
:::

3 つの例が続きます。

1. *リスト。* $F \colon \mathsf{Set} \to \mathsf{Mon}$ が $S$ を自由モノイド $S^\ast$ に送信し、$G$ を忘れさせます。次に、$G F(S) = S^\ast$、$\eta_S(s) = [s]$。係数 $\varepsilon_M$ は、モノイド $M$ の要素のリストを乗算します。 $M = S^\ast$ ではリストのリストが連結されるため、$\mu_S$ は平坦化されます。これがリストモナドです。
2. *たぶん。* $F$ がセット $X$ を指定されたセット $(X + 1, \ast)$ に送信し、$G$ が基点を忘れるようにします。 $\ast$ は基点に移動する必要があるため、尖ったセットのマップ $X + 1 \to Y$ はマップ $X \to Y$ になります。カウンティ $\varepsilon_{(Y, y_0)} \colon G(Y) + 1 \to Y$ は $Y$ 上の ID であり、$\ast$ を $y_0$ に送信します。 $F(X)$ では、2 つの新しいポイントが結合されます。これはおそらくモナドです。
3. *個別のスペース。* $D \dashv U$ (@prop:adj-discrete-indiscrete)、$U D(S) = S$、および $\eta$ と $\mu$ の両方の場合は、ID です。 $\mathsf{Set}$ のモナドはアイデンティティ モナドです。 $\mathsf{Top}$ 上のコモナド $D U$ は、上記の 2 番目のコモナドです。

@sec:mnd-examples の 2 つのモナドも付属語から来ています。アクション モナドは、無料の $G$ セット $G \times X$ と忘却関手から来ています。 @sec:mnd-algebras が示すように、冪集合 モナドは自由完全結合セミラティスから来ています。ポセット間のガロア接続 $f \dashv g$ は、付加のモナドである閉包演算子 $g \circ f$ を与えます。

::: check chk:mnd-definition
1. $\mathsf{Set}$ 上の付加物 $- \times Y \dashv (-)^Y$ のモナド $G F$ は何ですか? $\eta_X$と書きます。
2. ポセット $\{0 < 1 < 2\}$ 上で、$c(0) = 1$、$c(1) = 1$、$c(2) = 2$ を含むマップ $c$ はモナドですか?マップは$c(0) = 2$、$c(1) = 1$、$c(2) = 2$ですか?
3. フリーグループ付加については、$\mu_S$を一言で記述してください。
:::
