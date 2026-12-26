---
title: 付属品
---

このセクションでは、付属語を 3 つの方法で定義します。つまり、ホム集合の自然な全単射による方法、単位と計数単位による方法、および普遍的な矢印による方法です。 3 つの定義は同じ概念を提供しており、いくつかの例ではそれぞれの方が使いやすいです。

## ホームセットの自然な全単射

@prop:adj-free-group の全単射には、各方向に 1 つずつ、合計 2 つの関手と、両側で自然なホム集合の全単射があります。一般的な形式は次のとおりです。

::: definition def:adj-adjunction (付属品)
$\mathcal{C}$ と $\mathcal{D}$ を局所的な小さなカテゴリとし、$F \colon \mathcal{C} \to \mathcal{D}$ と $G \colon \mathcal{D} \to \mathcal{C}$ を関手とします。 $F$ と $G$ の間の **付属物** は全単射のファミリーです
$$ \varphi_{X, Y} \colon \mathcal{D}(F(X), Y) \to \mathcal{C}(X, G(Y)) , $$
$\mathcal{C}$ の各オブジェクト $X$ と $\mathcal{D}$ の各オブジェクト $Y$ に 1 つ、つまり $X$ と $Y$ では自然です。 $\mathcal{D}$ の $\mathcal{C}$、$h \colon F(X) \to Y$、$k \colon Y \to Y'$ のすべての射について、
$$ \varphi_{X', Y'}(k \circ h \circ F(u)) = G(k) \circ \varphi_{X, Y}(h) \circ u . $$ {#eq:adj-natural}
この場合、$F$ は $G$ の **左随伴**、$G$ は $F$ の **右随伴**です。 $F \dashv G$と書きます。
:::

::: lean def:adj-adjunction
:::

射 $\varphi(h) \colon X \to G(Y)$ は $h \colon F(X) \to Y$ の転置であり、$\varphi^{-1}(f)$ は $f$ の転置です。 $\varphi$ のインデックスを削除することがよくあります。左随伴 $F$ はホームセットの左側に最初に出現するもので、右随伴 $G$ は 2 位に出現します。

方程式 @eq:adj-natural は $u = 1_X$ または $k = 1_Y$ で成り立ち、これら 2 つのケースは一般的なケースを暗示しています。したがって、第 2 章の意味では、$\varphi$ は $X$ と $Y$ で別々に自然です。$\mathcal{C}^{\mathrm{op}} \times \mathcal{D}$ から $\mathsf{Set}$ までの 2 つの関手 $\mathcal{D}(F(-), -)$ と $\mathcal{C}(-, G(-))$ は自然に同型です。逆全単射も自然です。$\varphi^{-1}$ を @eq:adj-natural の両側に適用すると、次のようになります。
$$ \varphi^{-1}(G(k) \circ f \circ u) = k \circ \varphi^{-1}(f) \circ F(u) $$ {#eq:adj-natural-inverse}
$f \colon X \to G(Y)$ごとに。

3 つの例が手元にあります。

1. 自由群関手は、@prop:adj-free-group によって、忘却関手 $U \colon \mathsf{Grp} \to \mathsf{Set}$ に隣接したままになります。
2. @ex:adj-free-three により、フリー モジュール 関手 $S \mapsto R^{(S)}$ は $U \colon \mathsf{Mod}_R \to \mathsf{Set}$ に左随伴され、$S \mapsto \mathbb{Z}[S]$ は $U \colon \mathsf{CRing} \to \mathsf{Set}$ に左随伴されます。
3. 自由モノイド関手 $S \mapsto S^\ast$ は $U \colon \mathsf{Mon} \to \mathsf{Set}$ に随伴されたままになります。

@fig:adj-hom-sets は、加算中の $S = \{a, b\}$ とモノイド $\mathbb{Z}/2$ の 3 番目の例の全単射を示します。準同型は、$a$ および $b$ の値によって決定されます。 4 つの値のペアは、ゼロ マップ、$2$ を法とする文字数 $a$、$2$ を法とする文字数 $b$、および $2$ を法とする長さの 4 つの準同型を与えます。

::: figure fig:adj-hom-sets {fig=f6-adj-hom-sets width=0.85}
自由モノイド付加のホム集合の自然な全単射 (2 列の矢印として)。左: $S = \{a, b\}$ の自由モノイドから加算下のモノイド $\mathbb{Z}/2$ までの 4 つのモノイド準同型。ここで、$|w|_a$ は単語 $w$ 内の文字 $a$ の数です。右: $S$ から $U(\mathbb{Z}/2)$ までの 4 つのマップ。全単射は、準同型写像 $h$ を文字への制限、写像 $U(h) \circ \eta_S$ に送ります。プログラムは、長さ $3$ から $\mathbb{Z}/2$ までのすべてのマップをリストし、空のワードを $0$ に送信し、連結 $uv$ から $h(u) + h(v)$ に送信するマップを保持します。正確に 4 つが残っていること、それらが左列の 4 つのマップであること、およびその制限がマップ $S \to \mathbb{Z}/2$ への全単射であることをチェックします。
:::

## ユニットとカウント

全単射 $\varphi$ は、射の 2 つの特別な族に恒等情報を送信します。各 $X$ について、$F(X)$ の恒等式は射 $F(X) \to F(X)$ であり、その転置は射 $X \to G(F(X))$ です。各 $Y$ について、$G(Y)$ の恒等式は射 $G(Y) \to G(Y)$ であり、その転置は射 $F(G(Y)) \to Y$ です。

::: definition def:adj-unit-counit (ユニットとカウント)
$\varphi$ を付属語 $F \dashv G$ とします。 **付属の単位**は家族です
$$ \eta_X = \varphi_{X, F(X)}(1_{F(X)}) \colon X \to G(F(X)) , $$
そして**付属物の単位**は家族です
$$ \varepsilon_Y = \varphi^{-1}_{G(Y), Y}(1_{G(Y)}) \colon F(G(Y)) \to Y . $$
**三角形の恒等式**は 2 つの方程式です
$$ \varepsilon_{F(X)} \circ F(\eta_X) = 1_{F(X)} , \qquad G(\varepsilon_Y) \circ \eta_{G(Y)} = 1_{G(Y)} , $$
$\mathcal{C}$ のすべてのオブジェクト $X$ および $\mathcal{D}$ の $Y$。
:::

::: lean def:adj-unit-counit
:::

無料グループの場合、$\eta_S \colon S \to U(F(S))$ には @sec:adj-free と同様に文字が含まれます。指数 $\varepsilon_G \colon F(U(G)) \to G$ は準同型写像であり、その文字への制限が $U(G)$ の正体です。 $F(U(G))$ の文字は $G$ の要素であるため、$\varepsilon_G$ は $G$ で計算された積 $g_1^{\pm 1} \cdots g_n^{\pm 1}$ に単語 $g_1^{\pm 1} \cdots g_n^{\pm 1}$ を送信します。言葉を評価してくれるのです。無料モジュールの場合、$\varepsilon_N \colon R^{(N)} \to N$ は正式な組み合わせ $\sum r_n e_n$ を $N$ の要素 $\sum r_n n$ に送信します。自由モノイドの場合、$\varepsilon_M$ は $M$ の要素のワードを乗算します。

次の定理はこの章の主要なツールです。これは、単位とカ単位が付加を決定し、三角形の恒等性を持つ 2 つの自然な変換が付加から生じることを示しています。

::: theorem thm:adj-unit-counit (ユニットおよびカウント別の付属品)
$F \colon \mathcal{C} \to \mathcal{D}$ と $G \colon \mathcal{D} \to \mathcal{C}$ を関手とします。

1. $\varphi$ を付属語 $F \dashv G$ とし、単位 $\eta$ と単位 $\varepsilon$ を指定します。この場合、$\eta \colon 1_{\mathcal{C}} \Rightarrow G \circ F$ と $\varepsilon \colon F \circ G \Rightarrow 1_{\mathcal{D}}$ は自然な変換であり、三角形の恒等式が保持され、
$$ \varphi(h) = G(h) \circ \eta_X , \qquad \varphi^{-1}(f) = \varepsilon_Y \circ F(f) $$ {#eq:adj-transpose}
すべての $h \colon F(X) \to Y$ および $f \colon X \to G(Y)$。
2. 逆に、$\eta \colon 1_{\mathcal{C}} \Rightarrow G \circ F$ と $\varepsilon \colon F \circ G \Rightarrow 1_{\mathcal{D}}$ を三角形恒等式を満たす自然変換とする。次に、マップ $\varphi(h) = G(h) \circ \eta_X$ は、単位 $\eta$ および単位 $\varepsilon$ を含む付属物 $F \dashv G$ を形成します。
:::

::: proof
1. $u = 1_X$ と $h = 1_{F(X)}$ を @eq:adj-natural に入れ、$k$ の名前を $h$ に変更します。これにより、$\varphi(h) = G(h) \circ \varphi(1_{F(X)}) = G(h) \circ \eta_X$ が得られます。同様に、@eq:adj-natural-inverse と $k = 1_Y$、$f$ の代わりに $1_{G(Y)}$、$u$ の代わりに $f \colon X \to G(Y)$ を使用すると、$\varphi^{-1}(f) = \varepsilon_Y \circ F(f)$ になります。

$\eta$ の自然さについては、$u \colon X \to X'$ とします。 @eq:adj-transpose と $h = F(u)$、$\varphi(F(u)) = G(F(u)) \circ \eta_X$ による。 @eq:adj-naturalと$h = 1_{F(X')}$、$\varphi(1_{F(X')} \circ F(u)) = \eta_{X'} \circ u$によって。つまり$G(F(u)) \circ \eta_X = \eta_{X'} \circ u$。 $\varepsilon$ の自然性は 2 番目の式と同じようになります。$k \circ \varepsilon_Y$ と $\varepsilon_{Y'} \circ F(G(k))$ は両方とも、$k \colon Y \to Y'$ の $\varphi^{-1}(G(k))$ に等しいです。

三角形の恒等式の場合、式を恒等式に適用します。
$$ 1_{F(X)} = \varphi^{-1}(\eta_X) = \varepsilon_{F(X)} \circ F(\eta_X) , \qquad 1_{G(Y)} = \varphi(\varepsilon_Y) = G(\varepsilon_Y) \circ \eta_{G(Y)} . $$

2. $f \colon X \to G(Y)$ を $\psi(f) = \varepsilon_Y \circ F(f)$ とします。 $h \colon F(X) \to Y$ の場合、$\varepsilon$ の自然性と最初の三角形恒等式により、次のことが得られます。
$$ \psi(\varphi(h)) = \varepsilon_Y \circ F(G(h)) \circ F(\eta_X) = h \circ \varepsilon_{F(X)} \circ F(\eta_X) = h . $$
$f \colon X \to G(Y)$ の場合、$\eta$ の自然性と 2 番目の三角形恒等性により次のことが得られます。
$$ \varphi(\psi(f)) = G(\varepsilon_Y) \circ G(F(f)) \circ \eta_X = G(\varepsilon_Y) \circ \eta_{G(Y)} \circ f = f . $$
したがって、$\varphi$ と $\psi$ は逆全単射です。 @eq:adj-natural の場合は、$u \colon X' \to X$ および $k \colon Y \to Y'$ とします。 $\eta$ の性質により、
$$ \varphi(k \circ h \circ F(u)) = G(k) \circ G(h) \circ G(F(u)) \circ \eta_{X'} = G(k) \circ G(h) \circ \eta_X \circ u = G(k) \circ \varphi(h) \circ u . $$
最後に、$\varphi(1_{F(X)}) = \eta_X$ と $\psi(1_{G(Y)}) = \varepsilon_Y$ なので、$\varphi$ の単位とカウントは、$\eta$ と $\varepsilon$ になります。
:::

::: lean thm:adj-unit-counit
:::

したがって、付属物は三角形恒等式を備えた 4 倍の $(F, G, \eta, \varepsilon)$ であり、全単射を書き留めなくても付属物をチェックできます。 @fig:adj-triangles は 2 つのアイデンティティを描きます。集合 $X$ の自由モノイドの場合、射 $F(\eta_X)$ は単語 $x_1 \cdots x_n$ を 1 文字の単語の単語 $(x_1) \cdots (x_n)$ に変換し、$\varepsilon_{F(X)}$ はそれらを $x_1 \cdots x_n$ に連結し直します。モノイド $M$ の場合、マップ $\eta_{U(M)}$ は $m$ を 1 文字の単語 $(m)$ に変換し、それを $U(\varepsilon_M)$ で乗算して $m$ にします。

::: figure fig:adj-triangles {fig=f6-adj-triangles width=0.9}
2 つの三角形の恒等式。自由モノイド付加物がチェックされます。左: $F(\eta_X)$ に続く $\varepsilon_{F(X)}$ は、$F(X)$ のアイデンティティです。右: $\eta_{G(Y)}$ に続く $G(\varepsilon_Y)$ は、$G(Y)$ のアイデンティティです。ここで、$F$ は単語の自由なモノイドにセットを送信し、$G$ は忘れ、$\eta_X$ は長さ 1 の単語に文字を送信し、$\varepsilon_M$ はモノイド $M$ の要素の単語を乗算します。プログラムは、$X = \{a, b\}$ よりも最大 $3$ の長さのすべての単語の左の同一性をチェックします。$F(\eta_X)$ は単語を 1 文字の単語の単語に変換し、$\varepsilon_{F(X)}$ はそれらを連結して戻します。加算ではモノイド $\mathbb{Z}/3$、乗算では $\{0, 1\}$ が正しいかどうかをチェックします。要素 $m$ は単語 $(m)$ になり、乗算されて $m$ になります。
:::

## 機械による三角形の同一性のチェック

有限カテゴリの場合、@thm:adj-unit-counit は「これは付属物ですか?」という質問を返します。有限チェックに入る。パッケージ `galois` は、@sec:cat-definition のテーブルによって有限カテゴリ、その 2 つのテーブルによって関手、およびそのコンポーネントのリストによって自然変換を格納します。タイプ `Adjunction` のメソッド `Check` は、最初に $F$ と $G$ が関手であることをテストします。次に、各 $\eta_x$ が $x$ から $G(F(x))$ に、各 $\varepsilon_y$ が $F(G(y))$ から $y$ になること、$\eta$ と $\varepsilon$ が自然であること、および 2 つの三角形の恒等式が保持されることをテストします。

::: algorithm alg:adj-triangles (有限カテゴリ間の付加物の三角形恒等式)
1. $F$ と $G$ が関手であること、および $\eta$ と $\varepsilon$ のコンポーネントの両端が正しいことを確認してください
2. $\mathcal{C}$ の各射 $f \colon x \to x'$ について、$G(F(f)) \circ \eta_x = \eta_{x'} \circ f$ であることを確認します。
3. $\mathcal{D}$ の各射 $g \colon y \to y'$ について、$g \circ \varepsilon_y = \varepsilon_{y'} \circ F(G(g))$ であることを確認します。
4. $\mathcal{C}$ の各オブジェクト $x$
5. | $\varepsilon_{F(x)} \circ F(\eta_x) = 1_{F(x)}$ を確認してください
6. $\mathcal{D}$ の各オブジェクト $y$
7. | $G(\varepsilon_y) \circ \eta_{G(y)} = 1_{G(y)}$ を確認してください
:::

::: lean alg:adj-triangles
:::

最後の 2 つのループはパッケージのこれらの行です。

```go file=examples/F6/galois/galois.go region=triangles
for x := 0; x < C.Objects; x++ {
    if D.Comp[a.Counit[F.Ob[x]]][F.Mor[a.Unit[x]]] != D.Id[F.Ob[x]] {
        return fmt.Errorf("galois: the left triangle fails at %d", x)
    }
}
for y := 0; y < D.Objects; y++ {
    if C.Comp[G.Mor[a.Counit[y]]][a.Unit[G.Ob[y]]] != C.Id[G.Ob[y]] {
        return fmt.Errorf("galois: the right triangle fails at %d", y)
    }
}
```

テスト `TestTriangles` は、オブジェクト $0$、$1$、および $2$ を持つカテゴリ $\mathcal{C}$ と、$p \circ u = q \circ u = v$ を持つ射 $u \colon 0 \to 1$、$v \colon 0 \to 2$ および $p, q \colon 1 \to 2$ をとります。オブジェクト $0$ は初期のものです。 $\mathsf{1}$ を 1 つのオブジェクトと 1 つの射を持つ圏とし、$F \colon \mathsf{1} \to \mathcal{C}$ がオブジェクト $0$ を選択し、$G \colon \mathcal{C} \to \mathsf{1}$ を唯一の関手とする。 $y$ のカウント単位は射 $0 \to y$ であり、`Check` は加法 $F \dashv G$ を受け入れます。 $F$ が代わりにオブジェクト $1$ を選択すると、カウント単位として機能する射 $1 \to 0$ がないため、どの選択肢も通過できず、`Check` はテストで試行された選択肢を拒否します。一般に、オブジェクト $X$ を選択する関手 $\mathsf{1} \to \mathcal{C}$ は、$X$ が初期のときとまったく同じように $\mathcal{C} \to \mathsf{1}$ に隣接したままになります。実際、全単射 $\mathcal{C}(X, Y) \cong \mathsf{1}(\ast, \ast)$ は、各 $Y$ に対して射 $X \to Y$ が 1 つだけ存在することを示しています。

## ユニバーサルアロー

マップ $\eta_S$ を持つフリー グループ $F(S)$ は普遍的な矢印です。$S$ からグループへのすべてのマップは、正確に 1 つの方法でそれを通過します。左随伴は、オブジェクトごとに 1 つのユニバーサル矢印を選択します。

::: definition def:adj-universal-arrow (ユニバーサルアロー)
$G \colon \mathcal{D} \to \mathcal{C}$ を関手とし、$X$ を $\mathcal{C}$ のオブジェクトとします。 $X$ から $G$ への **ユニバーサル アロー** は、$\mathcal{D}$ のオブジェクト $A$ と次の性質を持つ射 $\eta \colon X \to G(A)$ のペア $(A, \eta)$ です。 $\mathcal{D}$ の各オブジェクト $Y$ と各 $f \colon X \to G(Y)$ には、$G(h) \circ \eta = f$ を持つ $h \colon A \to Y$ が 1 つだけ存在します。二重に、関手 $F \colon \mathcal{C} \to \mathcal{D}$ から $\mathcal{D}$ のオブジェクト $Y$ へのユニバーサル アローは、$(B, \varepsilon)$ と $\varepsilon \colon F(B) \to Y$ のペアであり、各 $f \colon F(X) \to Y$ はちょうど 1 つの $h \colon X \to B$ に対して $\varepsilon \circ F(h)$ になります。
:::

::: lean def:adj-universal-arrow
:::

$X$ から $G$ へのユニバーサル矢印は、@def:yon-universal-element と同様、関手 $\mathcal{C}(X, G(-)) \colon \mathcal{D} \to \mathsf{Set}$ のユニバーサル要素です。要素は $\eta \in \mathcal{C}(X, G(A))$ で、関手は $h$ を $f \mapsto G(h) \circ f$ に送信します。したがって、@thm:yon-unique により、$X$ から $G$ までの 2 つの汎用矢印 $(A, \eta)$ と $(A', \eta')$ は、$G(h) \circ \eta = \eta'$ を持つ 1 つの $h \colon A \to A'$ によって関連付けられ、$h$ は同型です。 3 つの例:

1. $(F(S), \eta_S)$ は、@thm:pres-universal による $S$ から $U \colon \mathsf{Grp} \to \mathsf{Set}$ までのセットのユニバーサルアローです。
2. グループ $G$ の場合、商マップ $\pi \colon G \to G/G'$ は、A3、@prop:hom-abelianization による、$G$ から包含 $\mathsf{Ab} \to \mathsf{Grp}$ への普遍的な矢印です。
3. 完全に規則的な空間 $X$ の場合、$\iota \colon X \to \beta X$ の埋め込みは、$X$ から、G1、@def:tych-stone-cech によるコンパクト ハウスドルフ空間の $\mathsf{Top}$ への包含への普遍的な矢印です。

::: theorem thm:adj-universal-arrows (ユニバーサル矢印からの左随伴物)
$G \colon \mathcal{D} \to \mathcal{C}$ を関数とします。次に、$\mathcal{C}$ の各オブジェクト $X$ が $(A_X, \eta_X)$ から $G$ へのユニバーサル矢印を持つとき、$G$ は左随伴を持ちます。この場合、$X \mapsto A_X$ を関手 $F$ と $\eta \colon 1_{\mathcal{C}} \Rightarrow G \circ F$ ナチュラルにし、その後 $F \dashv G$ と単位 $\eta$ を作成する方法が 1 つだけあります。
:::

::: proof
$\varphi$ を、ユニット $\eta$ を備えた付属品 $F \dashv G$ とします。 @thm:adj-unit-counit、$\varphi(h) = G(h) \circ \eta_X$ による。 $\varphi$ は全単射であるため、各 $f \colon X \to G(Y)$ は 1 つの $h$ に対して $G(h) \circ \eta_X$ と等しくなります。したがって、$(F(X), \eta_X)$ は普遍的な矢印です。

逆に、$X$ごとにユニバーサルアロー$(A_X, \eta_X)$を選択し、$F(X) = A_X$を置きます。 $u \colon X \to X'$ の場合、射 $\eta_{X'} \circ u \colon X \to G(F(X'))$ は、正確に 1 つの $h \colon F(X) \to F(X')$ に対して $G(h) \circ \eta_X$ として因数分解され、$F(u) = h$ を置きます。したがって、$G(F(u)) \circ \eta_X = \eta_{X'} \circ u$、これは $\eta$ の自然性であり、一意性は、$F(u)$ 以外の選択肢が $\eta$ を自然にするものではないことを示しています。 $F$ は関手です。$1_{F(X)}$ は $\eta_X$ を因数分解し、$F(u') \circ F(u)$ は $\eta_{X''} \circ u' \circ u$ を因数分解するため、一意性により $F(1_X)$ と $F(u' \circ u)$ になります。

$h \colon F(X) \to Y$ を $\varphi(h) = G(h) \circ \eta_X$ とします。それは普遍的性質による全単射です。 $\varphi(k \circ h) = G(k) \circ \varphi(h)$以降、$Y$では当然です。 $X$では当然のことですが、$u \colon X' \to X$では、
$$ \varphi(h \circ F(u)) = G(h) \circ G(F(u)) \circ \eta_{X'} = G(h) \circ \eta_X \circ u = \varphi(h) \circ u . $$
したがって、$\varphi$ は付属品であり、$\varphi(1_{F(X)}) = \eta_X$ はその単位です。
:::

::: lean thm:adj-universal-arrows
:::

証明では、オブジェクトごとに 1 つの普遍的な矢印が選択されます。 $\mathsf{Set}$ のように、オブジェクトが適切なクラスを形成する場合、クラスに選択された公理の形式が使用され、基礎に関する書籍ではこの点が扱われます。この章の例では、削減された単語のグループなど、自然な選択が行われています。双対性により、各 $Y$ が $F$ からのユニバーサル矢印 $(B_Y, \varepsilon_Y)$ を持つとき、$F \colon \mathcal{C} \to \mathcal{D}$ はまさに右随伴を持ちます。

::: check chk:adj-definition
1. 自由アーベル群加法 $\mathbb{Z}^{(-)} \dashv U$ については、係数 $\varepsilon_A \colon \mathbb{Z}^{(U(A))} \to A$ を記述し、$A = \mathbb{Z}/7$ の $\varepsilon_A(3 e_1 - 2 e_5)$ を計算します。
2. 文字 $s$ の自由基付加の最初の三角形の同一性を確認します。その $F(\eta_S)(s)$ を計算し、次に $\varepsilon_{F(S)}$ を計算します。
3. フリーグループ付加では、$f \colon S \to U(G)$をマップとします。 @eq:adj-transpose の予測どおり、$\varepsilon_G \circ F(f)$ が @thm:pres-universal の準同型 $\bar f$ であることを示します。
:::
