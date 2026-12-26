---
title: 等価物
---

カテゴリの同型では、$G \circ F = 1$ と $F \circ G = 1$ が求められます。等価性では、自然同型までのこれらの方程式のみが求められます。

## 定義

::: definition def:eqv-equivalence (カテゴリの同等性)
$\mathcal{C}$ から $\mathcal{D}$ までの **カテゴリの等価物** は、関手 $G \colon \mathcal{D} \to \mathcal{C}$ と自然同型を備えた関手 $F \colon \mathcal{C} \to \mathcal{D}$ です。
$$ \eta \colon 1_{\mathcal{C}} \Rightarrow G \circ F , \qquad \varepsilon \colon F \circ G \Rightarrow 1_{\mathcal{D}} . $$
この場合、$G$ は $F$ の逆等価になります。このようなデータが存在する場合、$\mathcal{C}$ と $\mathcal{D}$ は **同等のカテゴリ**であり、$\mathcal{C} \simeq \mathcal{D}$ と書きます。
:::

::: lean def:eqv-equivalence
:::

したがって、$\mathcal{C}$ の各オブジェクト $X$ には同型 $\eta_X \colon X \to G(F(X))$ があり、各射 $f \colon X \to X'$ に対して正方形 $G(F(f)) \circ \eta_X = \eta_{X'} \circ f$ は可換です。同様に、$\varepsilon_Y \colon F(G(Y)) \to Y$ は $\mathcal{D}$ の各 $Y$ の同型写像であり、$Y$ では当然です。カテゴリの同型は、恒等式の $\eta$ および $\varepsilon$ と等価です。

グループイドが最初の例を示します。 $n \ge 0$ の場合、$\mathcal{B}_n$ を、そのオブジェクトが $n$ 要素を持つ集合であり、射が全単射であるカテゴリとする。グループイド(@ex:cat-groupoids)です。対称群の 1 つのオブジェクト $\ast$ を持つカテゴリを $[n] = \{1, \dots, n\}$ とし、$\mathsf{B}S_n$ とします。 @fig:eqv-equivalence は $n = 2$ の場合を示します。

::: example ex:eqv-bijections (n 個の要素と対称群を含む集合)
カテゴリ $\mathcal{B}_n$ と $\mathsf{B}S_n$ は同等です。 $F \colon \mathsf{B}S_n \to \mathcal{B}_n$ が $\ast$ を $[n]$ に送信し、置換 $\sigma$ をそれ自体に送信します。他の方向の場合は、$n$ 要素を含む各セット $X$、全単射 $\varphi_X \colon X \to [n]$、$\varphi_{[n]} = 1_{[n]}$ を含む $X$ の番号付けを選択します。 $G(X) = \ast$ と $G(f) = \varphi_Y \circ f \circ \varphi_X^{-1}$ を $f \colon X \to Y$ にします。次に、中央の因子 $\varphi_Y^{-1} \circ \varphi_Y$ がキャンセルされるため、$G$ は恒等と複合を保持します。

ここで $G \circ F = 1$ は、$\varphi_{[n]}$ が ID であるため、$\eta$ が ID です。 Next, $F(G(X)) = [n]$. Let $\varepsilon_X = \varphi_X^{-1} \colon [n] \to X$. For $f \colon X \to Y$,
$$ \varepsilon_Y \circ F(G(f)) = \varphi_Y^{-1} \circ \varphi_Y \circ f \circ \varphi_X^{-1} = f \circ \varepsilon_X , $$
したがって、$\varepsilon$ は自然であり、各コンポーネントは全単射です。
:::

::: figure fig:eqv-equivalence {fig=f6-eqv-equivalence width=0.85}
$\mathsf{B}S_2$ と 2 つの要素を含むセット (3 つのセット $\{1, 2\}$、$\{1, 3\}$、および $\{2, 3\}$) と同等です。左: $s$ をスワップした 1 つのオブジェクト $\ast$。右: 3 つのセットとそれらの間の全単射の一部。破線の矢印は $F$ で、$s$ を $\{1, 2\}$ のスワップ $F(s)$ に送信します。灰色の矢印はコンポーネント $\varepsilon_X$ です。プログラムは、3 つのセット間のすべての $18$ 全単射を構築し、$G$ が関手であること、および $\varepsilon$ の各自然性平方が可換であることをチェックします。
:::

$\mathcal{B}_n$ には多くのオブジェクトがあるため、関手 $F$ は $n \ge 1$ の場合の圏の同型ではありません。同じ証明は、すべてのオブジェクトが同型である空でないグループイドは、そのオブジェクトの 1 つの自己同型群 (@exr:eqv-groupoid-connected) によって等価性まで既知であることを示します。

## 行列と空間

::: theorem thm:eqv-mat-vect (行列と空間は同等です)
$n$ を $K^n$ に送信し、$A$ を $x \mapsto Ax$ に送信する関手 $M \colon \mathrm{Mat}_K \to \mathsf{FinVect}_K$ は、圏の等価物です。つまり$\mathrm{Mat}_K \simeq \mathsf{FinVect}_K$。
:::

::: proof
各 $K^n$ の標準基底を使用して、有限次元の各空間 $V$ の順序基底 $b^V = (b_1, \dots, b_n)$ を選択します。 $G(V) = \dim V$にしましょう。線形マップ $T \colon V \to W$ の場合、$G(T)$ を選択した基底の $T$ の行列とします。その列 $j$ は、基底 $b^W$ の $T(b^V_j)$ の座標を保持します。複合行列の行列は行列の積であり、$1_V$ の行列は恒等行列 (A1、@thm:composition-matrix、その証明は任意の体上の任意の基底に対して機能します) です。したがって、$G$ は関手です。

スペース $K^n$ のベースは標準のものなので、$G(M(A)) = A$ と $G \circ M = 1$ になります。次に、$M(G(V)) = K^n$と$n = \dim V$。 $\varepsilon_V \colon K^n \to V$ を同型写像 $x \mapsto x_1 b^V_1 + \dots + x_n b^V_n$ とする。行列 $A = G(T)$ を持つ $T \colon V \to W$ の場合、マップ $\varepsilon_W \circ M(A)$ と $T \circ \varepsilon_V$ の両方が標準ベクトル $e_j$ を $T(b^V_j) = \sum_i A_{ij} b^W_i$ に送信します。したがって、これらは等しく、$\varepsilon$ は自然であり、$M \circ G \Rightarrow 1$ は自然同型です。
:::

::: lean thm:eqv-mat-vect
:::

証明は、有限次元のあらゆる空間の基底を一度に選択します。これらのスペースは適切なクラスを形成するため、これはクラスに対する選択肢であり、ZFC では提供されません。カテゴリに関するほとんどの本がそうしているように、この本でもそれが可能です。 1 つの方法は、グローバル選択の公理です。もう 1 つは、クラスがセットになり、通常の選択公理が適用されるユニバース $U$ (@sec:cat-size) で作業することです。実際の選択は、線形マップを使用して計算し、基底を選択し、行列を操作するというおなじみの選択です。

## 予約注文とポーズセット

予約注文 $P$ は、$x$ から $y$ (@ex:cat-preorder-category) までの射を最大 1 つ含むカテゴリです。 $x \le y$ と $y \le x$ (@prop:cat-poset-iso) の場合、2 つの要素は同型です。これには $x \sim y$ と書きます。これは同値関係であり、順序は商集合 $P/{\sim}$ に渡されます。$x \le y$ の場合は $[x] \le [y]$ にします。 $x' \sim x$ および $y \sim y'$ の $x' \le x \le y \le y'$ 以降、これは明確に定義されています。 $[x] \le [y] \le [x]$ は $x \sim y$ を与えるので、これは半順序です。 @fig:eqv-preorder に例を示します。

::: example ex:eqv-preorder (予約注文はポセットに相当します)
$F \colon P \to P/{\sim}$ を商マップ $x \mapsto [x]$ とします。単調なので関手です。各クラス $c$ の代表 $r(c)$ を選択し、$G \colon P/{\sim} \to P$ を $c \mapsto r(c)$ とします。 $[x] \le [y]$は$r[x] \sim x \le y \sim r[y]$となるので単調です。すると、$F \circ G$は$P/{\sim}$の正体になります。そして $G(F(x)) = r[x] \sim x$ なので、同型 $\eta_x \colon x \to r[x]$ が存在します。各ホーム集合には最大でも 1 つの要素しかないため、すべての正方形は事前順序で可換になります。したがって、$\eta$ は自然であり、$P \simeq P/{\sim}$ です。
:::

::: figure fig:eqv-preorder {fig=f6-eqv-preorder width=0.8}
$|x| \le |y|$の場合は$x \le y$で$\{-2, -1, 0, 1, 2\}$で予約注文します。左: 同型要素のクラス、$\{0\}$、$\{-1, 1\}$、および $\{-2, 2\}$。クラス内で双方向の矢印が付いています。右: クラスのポセット、チェーン $0 < 1 < 2$。プログラムは、関係が事前順序であることを確認し、クラスを計算し、クラスの順序が明確に定義されており、チェーンであることを確認します。
:::

## 同値とは同値関係のことです

::: proposition prop:eqv-inverse (逆等価性)
$(F, G, \eta, \varepsilon)$ が $\mathcal{C}$ から $\mathcal{D}$ までの等価である場合、$(G, F, \varepsilon^{-1}, \eta^{-1})$ は $\mathcal{D}$ から $\mathcal{C}$ までの等価です。各恒等関数は等価です。
:::

::: proof
自然同型写像の逆は自然 (@thm:fnt-componentwise-iso) です。したがって、定義が $F$ と $G$ の役割を交換して求めているように、$\varepsilon^{-1} \colon 1_{\mathcal{D}} \Rightarrow F \circ G$ と $\eta^{-1} \colon G \circ F \Rightarrow 1_{\mathcal{C}}$ は自然同型です。恒等関数として $G = 1$ を取得し、$\eta$ と $\varepsilon$ の恒等を取得します。
:::

::: lean prop:eqv-inverse
:::

::: proposition prop:eqv-compose (同値の複合体)
$(F, G, \eta, \varepsilon)$ を $\mathcal{C}$ から $\mathcal{D}$ までの等価とし、$(F', G', \eta', \varepsilon')$ を $\mathcal{D}$ から $\mathcal{E}$ までの等価とします。この場合、$F' \circ F$ は $\mathcal{C}$ から $\mathcal{E}$ までの等価であり、逆等価は $G \circ G'$ です。
:::

::: proof
$\mathcal{C}$ の $X$ の場合は、$\theta_X = G(\eta'_{F(X)}) \circ \eta_X \colon X \to G G' F' F (X)$ とします。 $G$ は同型 (@prop:fnt-preserves-iso) を保持しているため、これは同型の複合体です。 $f \colon X \to Y$ の場合、$F(f)$ での $\eta'$ と $f$ での $\eta$ の自然性は次のようになります。
$$ G G' F' F(f) \circ G(\eta'_{F(X)}) \circ \eta_X = G(\eta'_{F(Y)}) \circ G F(f) \circ \eta_X = G(\eta'_{F(Y)}) \circ \eta_Y \circ f . $$
したがって、$\theta$ は $1_{\mathcal{C}} \Rightarrow (G \circ G') \circ (F' \circ F)$ の自然同型写像です。同様に、$\varepsilon'_Z \circ F'(\varepsilon_{G'(Z)})$ は自然同型写像 $(F' \circ F) \circ (G \circ G') \Rightarrow 1_{\mathcal{E}}$ です。
:::

::: lean prop:eqv-compose
:::

したがって、$\simeq$ は帰納的、対称的、推移的です。 The proposition also says that the equivalence $\mathrm{Mat}_K \simeq \mathsf{FinVect}_K$ and the equivalence of a preorder with its poset of classes can be combined with any other equivalence.

::: check chk:eqv-equivalence
1. @ex:eqv-preorderにおいて、$|x| \le |y|$の場合は$x \le y$、$P$は整数とします。 $P/{\sim}$とは何ですか？ $5$ クラスの $G$ の 2 つの選択肢は何ですか?
2. @thm:eqv-mat-vect の証明では、$V$ を基底 $(1, t)$ を持つ $\mathbb{R}$ 上の $2$ より小さい次数の多項式とし、$T$ を導関数 $V \to V$ とします。 $G(T)$とは何ですか？
3. groupoid に相当するカテゴリが groupoid であることを示します。
:::
