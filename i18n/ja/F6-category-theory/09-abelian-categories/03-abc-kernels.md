---
title: カーネルとコーカーネル
---

このセクションでは、普遍的な性質によって、ゼロ オブジェクトを持つ圏の射のカーネルとコーカーネルを定義します。カーネルはゼロ射を持つイコライザーであり、単射です。前加法範疇では、射はカーネルが 0 のときまさに単射となります。整数行列の場合、スミス正規形はカーネルとコーカーネルの両方を計算します。

## 定義

アーベル群の準同型 $f \colon A \to B$ のカーネルは、$k \colon K \to A$ および $f \circ k = 0$ を含む部分群 $K$ です。 $g \colon W \to A$ と $f \circ g = 0$ のそれぞれの準同型は $K$ の値を取るため、ちょうど 1 つの $u \colon W \to K$ に対して $g = k \circ u$ になります。このプロパティは、要素のない同型写像まで $k$ に名前を付けます。

::: definition def:abc-kernel (カーネルとコーカーネル)
$\mathcal{C}$ をゼロオブジェクトの圏とし、$f \colon X \to Y$ を射とします。 **射のカーネル** $f$ は、$f k = 0$ を伴う射 $k \colon K \to X$ であり、$f g = 0$ を伴う射 $g \colon W \to X$ ごとに、$g = k u$ を伴う $u \colon W \to K$ が 1 つだけ存在します。 $f$ の **cokernel** は、$c f = 0$ を持つ射 $c \colon Y \to C$ であり、$h f = 0$ を持つ各 $h \colon Y \to V$ に対して、$h = v c$ を持つ $v \colon C \to V$ が 1 つだけ存在します。
:::

::: lean def:abc-kernel
:::

カーネルの場合は $\ker f \to X$、コーカーネルの場合は $Y \to \operatorname{coker} f$ と書きます。また、それらのオブジェクトの場合は $\ker f$ および $\operatorname{coker} f$ と書きます。 $f g = 0 g$ は $f g = 0$ と言っているため、$f$ のカーネルは、$f$ および $0 \colon X \to Y$ (@def:lim-equalizer) の [[イコライザー]] です。 $\mathsf{Ab}$ では、これは @prop:lim-kernel-equalizer です。コーカーネルは、$f$ と $0$ の [[コイコライザー]] です。したがって、カーネルは、各 [[categorical-limit|limit]] のような一意の同型まで一意です。カーネルは単相性です。$k u = k u'$ の場合、$g = k u$ は $f g = 0$ を満たし、$u$ の一意性により $u = u'$ が得られます。二重の意味で、コーカーネルは準同型です。 4 つの例が続きます。

1. *モジュール。* $\mathsf{Ab}$ と $\mathsf{Mod}_R$ では、$f$ のカーネルにはサブモジュール $\{x : f(x) = 0\}$ が含まれており、コーカーネルは商マップ $B \to B / \operatorname{im} f$ (@def:modh-quotient) です。 $h \colon B \to V$ と $h f = 0$ の準同型は $\operatorname{im} f$ で消えるため、商は正確に 1 つの方法で因数分解されます。
2. *グループ。* $\mathsf{Grp}$ では、$f \colon G \to H$ のカーネルには通常の [[group-kernel|kernel]] が含まれます。コーカーネルは商 $H \to H / N$ です。ここで、$N$ は $f(G)$ の [[normal-closure|normal Closure]] です。 $f(G)$ を無効にする準同型は、$N$ を無効にします。画像 $f(G)$ は正規である必要がないサブグループであるため、$H/N$ は予想よりも小さくなる可能性があります。
3. *ポイントされたセット。* $\mathsf{Set}_\ast$ では、$f \colon (X, x_0) \to (Y, y_0)$ のカーネルには、基点 $x_0$ を持つプリイメージ $f^{-1}(y_0)$ が含まれています。コカーネルは、$f(X)$ を基点に折りたたんで他の点を保持するマップ $Y \to Y / f(X)$ です。
4. *行列。* $\mathrm{Mat}_K$ では、$A \colon m \to n$ をランク $r$ の $n \times m$ 行列とします。カーネルは、列が $A$ のヌル空間の基礎を形成する $m \times (m - r)$ 行列です。コーカーネルは、その行が $A^{\mathsf{T}}$ のヌル空間の基礎を形成する $(n - r) \times n$ 行列です。

## カーネルと単相性

$\mathsf{Ab}$ では、カーネルが $0$ の場合、準同型射はまさに単射です。証明は減算します: $f(x) = f(x')$ は $f(x - x') = 0$ を与えます。カテゴリには減算する要素がありませんが、前加法カテゴリには射の差があります。

::: proposition prop:abc-mono-kernel (単型性とカーネル)
$\mathcal{C}$ をオブジェクトがゼロのカテゴリとし、$f \colon X \to Y$ とします。

1. $f$ が [[monomorphism]] の場合、$0 \to X$ は $f$ のカーネルです。
2. $\mathcal{C}$ が前加法である場合、以下は同等です。 $f$ は単型です。 $g$ と $f g = 0$ はそれぞれ $0$ です。射 $0 \to X$ は $f$ のカーネルです。
:::

::: proof
パート 1 では、$g \colon W \to X$ を $f g = 0$ にします。次に、$f g = f 0$、つまり、$f$ がモノラルなので、$g = 0$ になります。したがって、$g$ は $0 \to X$ まで因数分解され、因数分解 $W \to 0$ は一意になります。つまり、$0 \to X$ は $f$ のカーネルです。

パート 2 では、パート 1 と同様に、最初のステートメントが 2 番目のステートメントを与えます。2 番目のステートメントを仮定し、$f g = f g'$ とします。次に、双線形性により $f (g - g') = f g - f g' = 0$、つまり $g - g' = 0$ と $g = g'$ になります。つまり$f$はモノラルです。射 $g \colon W \to X$ は $g = 0$ のときに正確に $0 \to X$ を因数分解するため、2 番目と 3 番目のステートメントは同等です。
:::

::: lean prop:abc-mono-kernel
:::

パート 2 は、preadditive 構造がないと失敗します。 $\mathsf{Set}_\ast$ では、$f \colon \{\ast, a, b\} \to \{\ast, c\}$ が $\ast$ を $\ast$ に送信し、$a$ と $b$ の両方を $c$ に送信します。基点のプリイメージは $\{\ast\}$ なので、$f$ のカーネルは $0$ になります。ただし、$f$ は単射ではないため、単型ではありません。 @prop:abc-mono-kernel の双対は、前加法圏において、$Y \to 0$ が $f$ の共カーネルであるとき、$f$ は [[エピモーフィズム]] であることを示しています。 $\mathsf{Ab}$ では、$B / \operatorname{im} f = 0$ 以来、準同型は全射であることを示しています。

## 整数行列のカーネルを計算する

$n \times k$ 整数行列 $A$ は準同型 $\mathbb{Z}^k \to \mathbb{Z}^n$ です。 $\mathsf{Ab}$ のカーネルは、無料の $\mathbb{Z}^k$ のサブグループです (@thm:snf-submodule-free)。そのコアカーネルはグループ $\mathbb{Z}^n / A \mathbb{Z}^k$ です。 [[smith-normal-form|スミス正規形]] $P A Q = D$ (@thm:snf-smith) は両方を見つけます。ここで、$P$ と $Q$ は可逆整数行列で、$D$ には対角要素 $d_1 \mid d_2 \mid \dots \mid d_r$ があり、すべて非ゼロ、その他の場所はゼロです。

::: algorithm alg:abc-kernel (Kernel and cokernel of an integer matrix) {lean="none: Mathlib proves only that a Smith normal form exists and does not compute the two invertible matrices and the diagonal, and the other steps read off this form"}
1. $P$、$Q$、および $D = P A Q$ をスミス標準形式で、ランク $r$ で計算します
2. $K$ を、$Q$ の列 $r + 1, \dots, k$ の $k \times (k - r)$ 行列とします。
3. $T$ を $d_i$ と $d_i > 1$ のリストにする
4. $\ker A$ および $\operatorname{coker} A \cong \mathbb{Z}^{n - r} \oplus \bigoplus_{d \in T} \mathbb{Z}/d$ の基礎として $K$ を返します
:::

$j > r$ では、$A Q = P^{-1} D$ と $D$ の列 $j$ がゼロであるため、ステップ 2 の列はカーネル内にあります。これらはカーネル全体にまたがります。 $A x = 0$ の場合は、$x = Q y$、次に $D y = P A x = 0$、つまり $j \le r$ の場合は $y_j = 0$ と書き込みます。 $Q$ は反転可能なため、これらは独立しています。コーカーネルの場合、$P$ は $A \mathbb{Z}^k = A Q \mathbb{Z}^k$ を $D \mathbb{Z}^k$ にマップするため、ステップ 4 の合計である $\mathbb{Z}^n / A \mathbb{Z}^k \cong \mathbb{Z}^n / D \mathbb{Z}^k$ になります。コストはスミス正規形 (@alg:snf-smith) のコストです。関数 `KernelCokernel` は、A4 のパッケージ `smith` を呼び出します。

```go file=examples/F6/abelian/abelian.go region=kernel
s := smith.Smith[*big.Int](smith.Int{}, smith.Ints(a))
k := len(a[0])
var ker [][]*big.Int
for j := s.Rank; j < k; j++ { // A Q e_j = P^{-1} D e_j = 0
    v := make([]*big.Int, k)
    for i := range v {
        v[i] = s.Q[i][j]
    }
    ker = append(ker, v)
}
coker := smith.StructureOf(a) // Z^{n-r} ⊕ Z/d_1 ⊕ ... ⊕ Z/d_r
```

@fig:abc-kernel は、$2 \times 3$ 行列でアルゴリズムを実行します。

::: figure fig:abc-kernel {fig=f6-abc-kernel width=0.95}
スミス正規形によるマップ $\mathbb{Z}^3 \to \mathbb{Z}^2$ としての、行 $(2, 4, 4)$ および $(-6, 6, 12)$ を持つ整数行列 $A$ のカーネルとコーカーネル。左: $P A Q = D$ を含む可逆整数行列 $P$ および $Q$。ここで、$D$ には対角要素 $2$ および $6$ とゼロの 3 番目の列があります。右: $0 \to \mathbb{Z} \to \mathbb{Z}^3 \to \mathbb{Z}^2 \to \mathbb{Z}/2 \oplus \mathbb{Z}/6 \to 0$ の正確なシーケンス。 $Q$ の 3 番目の列 $(-2, 4, -3)$ はカーネルにまたがり、$D$ の対角線はコーカーネルを示します。プログラムは、$P A Q = D$、$\det P = 1$、および $\det Q = -1$ をチェックします。 $A k = 0$ と $k$ のエントリに gcd $1$ があること、および $\mathbb{Z}^2 / A \mathbb{Z}^3$ に $12$ クラス、つまり $A$ の $2 \times 2$ マイナー $36$、$48$、および $24$ の gcd があることを確認します。
:::

$\mathbb{Q}$ では、ランクが $2$ であるため、同じ行列には次元 $1$ のカーネルと $0$ のコーカーネルがあります。 $\mathbb{Z}$ を介して、コーカーネル $\mathbb{Z}/2 \oplus \mathbb{Z}/6$ は、有理計算で見逃したねじれを記録します。 $\mathbb{Z}$ 上のカーネルは、原始ベクトル $(-2, 4, -3)$ によって広がる、有理カーネル線上の整数点のセットです。

::: check chk:abc-kernels
1. $\mathbb{Z}/12$ 上の $4$ による乗算のカーネルとコーカーネルを見つけます。
2. $\mathsf{Grp}$ で、$S_3$ 内の交互グループ $A_3$ を含むコアカーネルを見つけます。
3. 整数行列 $\left(\begin{smallmatrix} 2 & 4 \end{smallmatrix}\right)$ のカーネルとコーカーネルをマップ $\mathbb{Z}^2 \to \mathbb{Z}$ として求めます。
:::
