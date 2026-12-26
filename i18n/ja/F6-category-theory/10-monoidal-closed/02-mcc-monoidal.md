---
title: モノイドカテゴリー
---

このセクションでは、モノイド カテゴリを定義し、7 つのインスタンスを与え、座標内のベクトル空間のアソシエーターを計算します。

## 定義

製品カテゴリ (@def:cat-product-category) の関手 $\otimes \colon \mathcal{C} \times \mathcal{C} \to \mathcal{C}$ は、2 つの変数 (@thm:fnt-bifunctor) の関手です。オブジェクト $A$ と $B$ をオブジェクト $A \otimes B$ に送信し、射 $f \colon A \to A'$ と $g \colon B \to B'$ を射 $f \otimes g \colon A \otimes B \to A' \otimes B'$ に送信します。
$$ (f' \circ f) \otimes (g' \circ g) = (f' \otimes g') \circ (f \otimes g) , \qquad 1_A \otimes 1_B = 1_{A \otimes B} . $$

::: definition def:mcc-monoidal (モノイダル圏)
**モノイダル圏** $(\mathcal{C}, \otimes, I, \alpha, \lambda, \rho)$ は、関手 $\otimes \colon \mathcal{C} \times \mathcal{C} \to \mathcal{C}$、オブジェクト $I$、および自然同型を持つ圏 $\mathcal{C}$ です。
$$ \alpha_{A, B, C} \colon (A \otimes B) \otimes C \to A \otimes (B \otimes C) , \qquad \lambda_A \colon I \otimes A \to A , \qquad \rho_A \colon A \otimes I \to A , $$
すべてのオブジェクト $A$、$B$、$C$、および $D$ について、五角形と三角形が交換できるようにします。
$$ (1_A \otimes \alpha_{B, C, D}) \circ \alpha_{A, B \otimes C, D} \circ (\alpha_{A, B, C} \otimes 1_D) = \alpha_{A, B, C \otimes D} \circ \alpha_{A \otimes B, C, D} , $$ {#eq:mcc-ペンタゴン}
$$ (1_A \otimes \lambda_B) \circ \alpha_{A, I, B} = \rho_A \otimes 1_B . $$ {#eq:mcc-triangle}
関手 $\otimes$ はモノイド積、$I$ は **ユニット オブジェクト**、$\alpha$ はアソシエーター、$\lambda$ と $\rho$ は左と右のユニターです。 $\alpha$、$\lambda$、および $\rho$ が単位である場合、モノイド カテゴリは厳密です。
:::

::: lean def:mcc-monoidal
:::

アソシエーターは、@sec:mcc-opening のように、同時に 3 つの変数を使用するのが自然です。五角形は、@fig:mcc-pentagon のように、$((A \otimes B) \otimes C) \otimes D$ の括弧を右に移動する 2 つの方法を比較します。三角形はアソシエータとユニタを接続します。

::: figure fig:mcc-pentagon {fig=f6-mcc-pentagon width=0.95}
モノイド カテゴリの五角形、および寸法 $1$、$2$、$2$、および $3$ の $\mathsf{Vect}_\mathbb{Q}$ の五角形。左: $A \otimes B \otimes C \otimes D$ を括弧で囲む 5 つの方法。$A \otimes B$ の代わりに $A B$ と書かれ、アソシエーターで結合されています。 $((A \otimes B) \otimes C) \otimes D$ から $A \otimes (B \otimes (C \otimes D))$ への 2 つのパスは等しいです。右: 寸法 $1$、$2$、$2$、および $3$ の $U$、$V$、$W$、および $X$ の場合、インデックス $(i, k, l, m)$ を持つ基底ベクトルは、各括弧のクロネッカー次数で同じ位置にあります。したがって、各アソシエータはサイズ $12$ の単位行列を持ちます。プログラムは、ネストされたペアとして両方のパスに沿って $12$ 基底ベクトルをたどり、パスが一致することと、5 つの次数が一致することをチェックします。
:::

## インスタンス

7 つの例が続きます。

1. *製品。* $\mathcal{C}$ を、オブジェクトの各ペア (@def:lim-terminal、@def:lim-product) に対して終端オブジェクト $1$ と選択された製品 $A \times B$ を持つカテゴリとします。アソシエーター $(A \times B) \times C \to A \times (B \times C)$ は、$A$、$B$、および $C$ への 3 つの射影をコンポーネントとする射です。ユニター $1 \times A \to A$ は投影です。 @eq:mcc-pentagon の両側は 4 つの突起をコンポーネントとして持っているため、それらは等しいです。三角形も同様に続きます。これがデカルトモノイド構造です。 $(\mathsf{Set}, \times, 1)$、$(\mathsf{Top}, \times, 1)$、$(\mathsf{Cat}, \times, 1)$、$(\mathsf{Vect}_K, \oplus, 0)$ となります。
2. *共積。* 二重に、初期オブジェクト $0$ と共積 $A + B$ を持つカテゴリは単イドであり、共積の注入によって $\alpha$ が与えられます。 $\mathsf{Set}$ では、これは空のセットを単位オブジェクト (@exr:mcc-set-sum) とする素結合 $A + B$ です。
3. *ベクトル空間* $(\mathsf{Vect}_K, \otimes, K)$ はモノイドであり、@sec:mcc-opening および $\rho(v \otimes c) = c v$ の同型を持ちます。 @eq:mcc-pentagon の両側が $((a \otimes b) \otimes c) \otimes d$ を $a \otimes (b \otimes (c \otimes d))$ に送信します。 @eq:mcc-triangle では、両側が $c \in K$ に対して $(a \otimes c) \otimes b$ を $c (a \otimes b)$ に送信します。純粋なテンソルは空間にまたがるので、両方の方程式が成り立ちます。
4. *アーベル群と加群。* $(\mathsf{Ab}, \otimes, \mathbb{Z})$ は、同じ式により、アーベル群のテンソル積とモノイドです。可換リング $R$ の場合、$\otimes_R$ を持つ $R$ モジュールと単位オブジェクト $R$ は、同様にモノイド カテゴリを形成します。 A6 はモジュールのテンソル積を構築します。
5. *エンド関手* カテゴリ $\mathcal{C}$ の場合、$[\mathcal{C}, \mathcal{C}]$ のオブジェクトを $F \otimes G = F \circ G$ とします。自然変換 $\theta \colon F \Rightarrow F'$ および $\psi \colon G \Rightarrow G'$ の場合、$\theta \otimes \psi = \theta \ast \psi \colon F \circ G \Rightarrow F' \circ G'$ を水平合成 (@def:fnt-horizontal) とします。交換則 (@thm:fnt-interchange) では、$\otimes$ が関手であると述べています。 $I = 1_{\mathcal{C}}$ では、これは厳密なモノイド カテゴリです。
6. *モノイド。* $(M, \cdot, e)$ をモノイドとします。集合 $M$ (@def:cat-discrete) の離散圏には恒等射しかありません。 $m \otimes n = m \cdot n$、$1_m \otimes 1_n = 1_{m \cdot n}$、$I = e$ では、厳密なモノイド カテゴリ (@exr:mcc-discrete) になります。
7. *行列。* 行列 (@def:cat-matrices) のカテゴリ $\mathrm{Mat}_K$ では、$m \otimes n = m n$ と $A \otimes B$ をクロネッカー積とします。 @prop:tp-kronecker-rules のルール $(A \otimes B)(C \otimes D) = A C \otimes B D$ は、$\otimes$ が関手であることを示しています。 $I = 1$ では、$(A \otimes B) \otimes C = A \otimes (B \otimes C)$ および $(1) \otimes A = A = A \otimes (1)$ 以来、これは厳密なモノイド カテゴリです。

最初の 4 つのインスタンスでは、アソシエータは ID ではありません。積が圏積であるモノイダル圏はデカルトと呼ばれますが、$(\mathsf{Vect}_K, \otimes, K)$ はデカルト (@sec:mcc-opening) ではありません。

## 座標における五角形

最後の例では、座標におけるベクトル空間のアソシエーターについて説明します。 $U$、$V$、および $W$ に、$0 \le i < m$、$0 \le k < n$、および $0 \le l < p$ のベース $e_i$、$f_k$、および $g_l$ があるものとします。 Kronecker 製品と同様に、$i n + k$ の代わりに $e_i \otimes f_k$ を使用して、$U \otimes V$ のベースを注文します。次に、$(e_i \otimes f_k) \otimes g_l$ は $(U \otimes V) \otimes W$ の $(i n + k) p + l$ の位置にあり、$e_i \otimes (f_k \otimes g_l)$ は $U \otimes (V \otimes W)$ の $i (n p) + (k p + l)$ の位置にあります。これらの数値は等しいです。したがって、$\alpha_{U, V, W}$ の行列は、サイズ $m n p$ の単位行列になります。 $n$ を $K^n$ に送信する関手 $\mathrm{Mat}_K \to \mathsf{Vect}_K$ は、有限次元空間 (@thm:eqv-mat-vect) 上での等価であり、$\mathrm{Mat}_K$ の厳密な構造を $\mathsf{Vect}_K$ の構造に変換します。 @fig:mcc-pentagon は、4 つのスペースについてこれをチェックします。

パッケージ `monoidal` は、次のアルゴリズムによって 2 つの行列のテンソル積を計算します。

::: algorithm alg:mcc-kronecker (2 つの行列のテンソル積)
1. $A$ を $n \times m$ とし、$B$ を $p \times q$ とし、$C$ を $n p \times m q$ ゼロ行列とします。
2. $0 \le i < n$、$0 \le j < m$、$0 \le k < p$、$0 \le l < q$用
3. | $c_{i p + k, j q + l} = a_{ij} b_{kl}$を設定
4. $C$を返す
:::

::: lean alg:mcc-kronecker
:::

このアルゴリズムは $n m p q$ 乗算を使用します。 $e_i$ と $f_k$ を $A$ と $B$ のターゲットのベースとし、$e'_j$ と $f'_l$ をソースのベースとします。 $C$ の行 $i p + k$ は $e_i \otimes f_k$ に属し、列 $j q + l$ から $e'_j \otimes f'_l$ に属するため、$C$ はクロネッカー順序の $A \otimes B$ の行列になります。

```go file=examples/F6/monoidal/monoidal.go region=kronecker
n, m, p, q := a.Rows(), a.Cols(), b.Rows(), b.Cols()
c := Zero(n*p, m*q)
for i := 0; i < n; i++ {
    for j := 0; j < m; j++ {
        for k := 0; k < p; k++ {
            for l := 0; l < q; l++ { // (e_i ⊗ f_k)-th row, (e'_j ⊗ f'_l)-th column
                c[i*p+k][j*q+l].Mul(a[i][j], b[k][l])
            }
        }
    }
}
```

関数 `Assoc` は、基底ベクトルの場所から $\alpha_{U, V, W}$ の行列を構築します。テストでは、それが恒等であることを確認し、ランダムな有理行列に対する @prop:tp-kronecker-rules の規則を確認します。

::: check chk:mcc-monoidal
1. $(\mathsf{Set}, \times, 1)$ では、要素に $\alpha$、$\lambda$、$\rho$ を書き込み、要素 $((a, \ast), b)$ の三角形を確認します。
2. $A = \begin{pmatrix} 1 & 2 \end{pmatrix}$ および $B = \begin{pmatrix} 0 & 1 \\ 1 & 0 \end{pmatrix}$ の @alg:mcc-kronecker によって $A \otimes B$ を計算します。 $\mathrm{Mat}_K$ のどのオブジェクトがソースとターゲットですか?
3. モノイド $M$ のモノイド範疇では、$\alpha_{a, b, c}$、$\lambda_a$、$\rho_a$ とは何ですか?
:::
