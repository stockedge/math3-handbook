---
title: 不平等
---

不等式は分析の証明を埋めます。ほとんどの手順では、仮説を追加したり、正の数を掛けたり、平方が負ではないことに注意したりします。このセクションでは、線形不等式に対して `linarith` を与え、その背後にある定理を証明します。次に、線形ではないステップに対して `nlinarith`、`positivity`、および `gcongr` を与えます。

## リナリス

戦術 `linarith` は、仮説に非負の係数を追加することで、仮説から導かれる目標を証明します。これは解決策のないシステムです: $x \ge 1$、$y \ge 1$、および $x + y \le 1$。

```lean
example (x y : ℝ) (h1 : 1 ≤ x) (h2 : 1 ≤ y) (h3 : x + y ≤ 1) : False := by linarith
```

@fig:auto-linarith-certificate の 3 つの半面には共通点がありません。 3 つの不等式の合計は 1 行で表示されます。それらを $1 - x \le 0$、$1 - y \le 0$、$x + y - 1 \le 0$ として書き込み、変数がキャンセルされ、合計は $1 \le 0$ となり、これは false になります。オプション `trace.linarith` は、`linarith` がまさにこれを見つけたことを示しています。以下は、その長いトレースの最初と最後の行です。

```text
[linarith] after preprocessing, linarith has 3 facts:
  [1 - x ≤ 0, 1 - y ≤ 0, x + y - 1 ≤ 0]
...
    [linarith] found a contradiction: [(0, 1), (1, 1), (2, 1), (3, 1)]
  [linarith] ✅️  Building final expression
    [linarith]
          -1 + (1 - x) + (1 - y) + (x + y - 1)
        should be both 0 and negative
```

番号 0 のファクトは $-1 < 0$ で、`linarith` はすべての問題に追加されます。ファクト 1、2、および 3 は仮説であり、それぞれに係数 1 が与えられます。合計 $-1 + (1 - x) + (1 - y) + (x + y - 1)$ は、`ring` により $0$ になりますが、これは 1 つの負の項と最大 $0$ の 3 つの項の合計であるため、負でもあります。これにより、`False` が得られます。

::: figure fig:auto-linarith-certificate {fig=f4-auto-linarith-certificate width=0.8}
ハーフプレーン $x \ge 1$、$y \ge 1$、および $x + y \le 1$。最初の 2 つは、線 $x + y = 2$ の上にある影付きの 4 分の 1 面で交わるので、3 番目の半面が欠けています。係数 $1, 1, 1$ を持つ 3 つの不等式の合計は、偽の不等式 $1 \le 0$ です。
:::

目標 $t \le c$ を証明するために、`linarith` はその否定 $t > c$ を仮説に追加し、同様に矛盾を探します。係数は検索の重要な出力です。

::: definition def:auto-certificate (Certificate) {lean="none: a notion about the output of a search, used in many forms"}
ステートメントの **証明書** は、プログラムが見つけたデータであり、そこからステートメントの証拠を検索せずにすぐにチェックできます。解のない線形不等式の場合、証明書は非負の係数のリストであり、各不等式に 1 つずつ対応します。これらの係数の不等式の合計は、数値間の偽の不等式でなければなりません。
:::

証明書の検索は長くて複雑になる可能性がありますが、チェックは `ring` を 1 回呼び出して不等式を追加するだけです。したがって、`linarith` が正しい必要はありません。チェックのみが必要であり、カーネルがチェックを行います。 Mathlib ではこの検索を神託と呼んでいます。ピンでは、デフォルトのオラクルはシンプレックス方式を使用し、`linarith (oracle := .fourierMotzkin)` は以下の方式を使用します。

## ファルカスの補題

システムに解決策がない場合に証明書が存在するのはなぜですか? `ℚ` や `ℝ` などの順序付けされたフィールド上の線形不等式の場合、これは定理です。各不等式を $a \cdot x \le b$ または $a \cdot x < b$ として記述します。ここで、$a \in K^n$、$b \in K$、および $a \cdot x$ は $a_j x_j$ の合計です。

::: theorem thm:auto-farkas (ファルカス)
$K$ を順序付けフィールドとし、$i \in I$ の $a_i \cdot x \le b_i$ および $i \in J$ の $a_i \cdot x < b_i$ を $x \in K^n$ の線形不等式の有限系とします。システムには、$\sum_i \lambda_i a_i = 0$ と $\sum_i \lambda_i b_i < 0$ のいずれかを持つ $i \in I \cup J$ の $\lambda_i \ge 0$、または一部の $i \in J$ の $\sum_i \lambda_i b_i = 0$ と $\lambda_i > 0$ がある場合にのみ、解決策がありません。
:::

係数 $\lambda_i$ は証明書です。組み合わせは $0 \le c$ と $c < 0$、または $0 < 0$ となります。 **ファルカス補題**の名前は、1902 [@farkas1902] でその形式を証明した Julius Farkas に由来しています。以下の証明では、フーリエが 1826 年 [@fourier1826] で記述し、モツキンが 1936 年 [@motzkin1936] で再度研究した、一度に 1 つの変数の消去を使用します。

$x_n$ の削除は次のように機能します。 $x_n$ の正の係数を持つ各不等式は $x_n$ の上限を与え、負の係数を持つ各不等式は下限を与えます。上限と下限の各ペアについて、$x_n$ の係数が逆になるように 2 つの不等式に正の数を乗算し、加算します。新しい不等式には $x_n$ は含まれません。下限はせいぜい上限だということです。 $x_n$ を含まない不等式も保持します。 @fig:auto-fourier-motzkin は、$n = 2$ のステップを示します。新しいシステムは、$x_1$ の軸上の古いセットの影を記述します。

::: figure fig:auto-fourier-motzkin {fig=f4-auto-fourier-motzkin width=1.0}
4 つの不等式から $y$ を消去します。左: $y$ (カラー) の 2 つの上限と 2 つの下限を持つ平面内の解のセット。右: 上限と下限の各ペアは、$y$ を含まない 1 つの不等式を与え、これら 4 つは、$x$ 軸上のセットの投影を記述します。
:::

::: proof
係数が存在する場合、解はありません。解 $x$ の場合、各不等式に $\lambda_i \ge 0$ を掛けて加算します。左側は $(\sum_i \lambda_i a_i) \cdot x = 0$ なので、$0 \le \sum_i \lambda_i b_i$、および $\lambda_i > 0$ が厳密な不等式に属する場合は $0 < \sum_i \lambda_i b_i$ になります。どちらの場合も、$\lambda_i$ の選択と矛盾します。

逆に、$n$ で帰納法を使用し、もう少し証明します。以下のシステムの各不等式は、最初のシステムの不等式の非負係数との組み合わせです。厳密な不等式に正の係数が含まれる場合、それは正確です。

$n = 0$ の場合、各不等式は $0 \le b_i$ または $0 < b_i$ となります。システムには解決策がないため、$b_i < 0$、$i \in J$、$b_i \le 0$ のいずれかが false になります。 $\lambda_i = 1$ と他のすべての係数 $0$ を取得します。

$n \ge 1$ にしましょう。システムを、$a_{i,n} > 0$ を使用した不等式のセット $P$、$a_{i,n} < 0$ を使用したセット $N$、および $a_{i,n} = 0$ を使用したセット $Z$ に分割します。 $p \in P$ および $q \in N$ の場合、不等式 $(-a_{q,n})$ 掛ける $p$ と $a_{p,n}$ 掛ける $q$ の係数 $0$ は $x_n$ になります。 $p$ または $q$ が厳密な場合は厳密です。 $S'$ を、$Z$ とともにすべてのペアに対するこれらの不等式の系とします。変数 $x_1, \dots, x_{n-1}$ のみがあります。

$S'$ には解決策がないことがわかります。 $y = (x_1, \dots, x_{n-1})$ が $S'$ を満たすとします。各 $p \in P$ は上限 $x_n \le u_p$ または $x_n < u_p$ を与えます。ここで、$u_p$ は $y$ から計算されます。各 $q \in N$ は下限 $\ell_q \le x_n$ または $\ell_q < x_n$ を与えます。 $(p, q)$ のペアの $S'$ の不等式は、$p$ または $q$ が厳密な場合、$\ell_q \le u_p$、および $\ell_q < u_p$ を示します。 $P$ と $N$ が両方とも空でない場合、$\ell$ を最大の $\ell_q$ とし、$u$ を最小の $u_p$ とします。次に$\ell \le u$。 $\ell < u$ の場合は、$K$ がフィールドであるため、存在する $x_n = (\ell + u)/2$ を取得します。 $\ell = u$ の場合、この値を達成する制限は厳密ではないため、$x_n = \ell$ が機能します。 $N$ が空の場合は、$x_n = u - 1$ を取得し、$P$ が空の場合は、$x_n = \ell + 1$ (両方が空の場合は、$0$) を取得します。いずれの場合も、$(y, x_n)$ は最初のシステムを満たしますが、これは矛盾です。

帰納法により、$S'$ は定理の性質を持つ係数 $\mu_k \ge 0$ を持ちます。 $S'$ の各不等式 $k$ は、係数 $c_{k,i} \ge 0$ を持つ最初のシステムの組み合わせです。 $\lambda_i = \sum_k \mu_k c_{k,i} \ge 0$にしましょう。 $\lambda_i$との組み合わせは、$S'$と$\mu_k$の組み合わせになります。 $x_1, \dots, x_{n-1}$ での係数は、$\mu_k$ の選択により $0$ になり、$S'$ の各不等式には係数 $0$ があるため、$x_n$ になります。その右側も同様です。 $0$ であれば、$S'$ の厳密な不等式 $k$ は $\mu_k > 0$ を持ち、その不等式は最初の系の厳密な不等式 $i$ で正の係数を持つので、$\lambda_i > 0$ になります。
:::

その証明はアルゴリズムです。また、`linarith` が順序付けされたフィールド上で完全である理由も示しています。仮説と否定された目標に共通の解決策がない場合、証明書が存在し、オラクルが証明書を見つけます。 `ℤ` および `ℕ` では、これは失敗します。システム $0 < 2x$ および $2x < 2$ には有理解 $x = 1/2$ がありますが、整数解がないため、`linarith` は失敗します。セクション 7.2 の `omega` がそれを証明しています。

::: algorithm alg:auto-fourier-motzkin (フーリエとモツキンの消去、証明書付き)
1. $n$ 変数の $m$ 不等式が与えられた。不等式 $i$ に係数ベクトル $e_i$ を与える
2. $j \leftarrow 1$から$n$用
3. | $x_j$ の係数の符号によって不等式を $P$、$N$、$Z$ に分割します
4. |システムを $Z$ に置き換え、それぞれの $p \in P$ と $q \in N$ の合計 $(-a_{q,j})\,p + a_{p,j}\,q$ を、同じ係数ベクトルの合計で置き換えます。
5. $0 \le b$ と $b < 0$、または $0 < b$ と $b \le 0$ の形式の各不等式について
6. |その係数ベクトルを返す: システムには解がありません
7. 「解決策が存在します」を返す
:::

プログラム `examples/F4/fm` は、証明からの $x_n$ の選択とともに、厳密な有理数 `big.Rat` に対してこれを実装し、解が存在する場合にそれを与えます。その関数 `Check` は証明書をテストし、それを見つけたコードを信頼しません。

```go file=examples/F4/fm/fm.go region=check
// Check tests a certificate without trusting the code that found it: the
// multipliers are nonnegative, the combination of the left sides is zero,
// and the combination of the right sides is negative, or zero with a
// strict inequality in the combination.
func Check(sys []Ineq, n int, cert []*big.Rat) bool {
    if len(cert) != len(sys) {
        return false
    }
    sum := make([]*big.Rat, n)
    for k := range sum {
        sum[k] = rat(0)
    }
    b, strict := rat(0), false
    for i, q := range sys {
        if cert[i].Sign() < 0 {
            return false
        }
        for k := range n {
            sum[k].Add(sum[k], new(big.Rat).Mul(cert[i], q.A[k]))
        }
        b.Add(b, new(big.Rat).Mul(cert[i], q.B))
        strict = strict || q.Strict && cert[i].Sign() > 0
    }
    for k := range n {
        if sum[k].Sign() != 0 {
            return false
        }
    }
    return b.Sign() < 0 || b.Sign() == 0 && strict
}
```

@fig:auto-linarith-certificate のシステムでは、プログラムは `linarith` と同様に係数 $(1, 1, 1)$ を返します。 $x + y \le 1$ の代わりに $x + y \le 3$ を使用すると、解 $(5/4, 3/2)$ が返されます。このテストでは、最大 3 つの変数と 5 つの不等式を使用して 2000 のランダム システムを実行します。 510 には解決策がなく、各回答は `Check` に合格しました。

排除にはコストがかかります。 $m/2$ 上限と $m/2$ 下限では、1 つのステップで $m^2/4$ 不等式が得られ、次のステップで再び 2 乗されます。 3 つの変数を使用したテストでは、16 個の不等式が 64、次に 477、次に 40 901 になりました。この増加が、Mathlib が線形計画法であるシンプレックス法をデフォルトで使用する理由です。

## ンリナリス

多くの不平等には仮説の積が必要です。 $0 \le a \le b$ から $a^2 \le b^2$ が続きますが、`linarith` は $a^2$ と $b^2$ をアトムとして認識し、失敗します。

```text
example (a b : ℝ) (ha : 0 ≤ a) (hab : a ≤ b) : a ^ 2 ≤ b ^ 2 := by linarith
error: linarith failed to find a contradiction
a b : ℝ
ha : 0 ≤ a
hab : a ≤ b
a✝ : b ^ 2 < a ^ 2
⊢ False
failed
```

戦術 `nlinarith` は、まず仮説をペアで乗算し、その積をリストに追加します。ここで、$(b - a) \cdot a \ge 0$ と $(b - a)(b - a) \ge 0$ は、ゴールが否定されて、アトム $a^2$、$ab$、および $b^2$ の線形証明書を与えます。多くの場合、適切な製品をヒントとして提供する必要があります。

```lean
example (a b : ℝ) (ha : 0 ≤ a) (hab : a ≤ b) : a ^ 2 ≤ b ^ 2 := by nlinarith
example (a b : ℝ) : 2 * a * b ≤ a ^ 2 + b ^ 2 := by nlinarith [sq_nonneg (a - b)]
```

ヒント `sq_nonneg (a - b)` がないと、乗算する仮説がないため、2 番目の目標は失敗します。これにより、目標は原子内で線形になります。$(a - b)^2 \ge 0$ は $a^2 - 2ab + b^2 \ge 0$ になります。

## 積極性

戦術 `positivity` は、`0 < e`、`0 ≤ e`、`e ≠ 0` の形の目標を証明します。 @fig:auto-positivity-tree と同様に、$e$ の構文ツリーを葉から上にたどって、各ノードにその子の符号から符号を与えます。たとえば、平方は $\ge 0$、指数は $> 0$、正項と非負項の合計は $> 0$ などとなります。

::: figure fig:auto-positivity-tree {fig=f4-auto-positivity-tree width=0.9}
$x^2 + |x| + e^y + 1$ のツリー。`positivity` が各ノードに与える符号付き。葉は変数 (符号なし) であり、定数 $1 > 0$ です。二乗、絶対値、指数はその形から符号を取得します。それぞれの合計は、他の項が $\ge 0$ である場合に、その項のより強い符号を取得します。
:::

```lean
example (x y : ℝ) : 0 < x ^ 2 + |x| + Real.exp y + 1 := by positivity
example (x : ℝ) (hx : 0 < x) : 0 < x ^ 2 + x / 3 + Real.sqrt x := by positivity
```

変数は、`hx` などの仮説からのみ符号を取得します。 `positivity` は演算を行いません。`0 < x - 1 + 2` では、`x - 1` に符号がないため、演算は失敗します。 (ここでは、$x = -2$ の目標は false ですが、`positivity` は、仮説 `0 < x` を持つ `0 < x - 1 + 2` など、この種の真の目標でも失敗します。) `0 < x ^ 2` では、正直なメッセージ `failed to prove strict positivity, but it would be possible to prove nonnegativity if desired` で失敗します。仮説 `x ≠ 0` を使用すると成功します。

## gcongr

同じ形の 2 つの式を比較するには、異なる部分を比較します。戦術 `gcongr` はこれを実行します。これは 2 つの側面を照合し、異なる部分の比較と因子の符号などの副次的な条件を目標として残します。可能な場合には、仮説からこれらの目標を閉じます。

```lean
example (a b c : ℝ) (h : a ≤ b) (hc : 0 ≤ c) : a * c ≤ b * c := by gcongr
example (a b : ℝ) (h : a ≤ b) : Real.exp a + 1 ≤ Real.exp b + 1 := by gcongr
example (x : ℝ) (hx : 0 < x) (h1 : x < 1) : x ^ 2 < 1 := by
  calc x ^ 2 < 1 ^ 2 := by gcongr
    _ = 1 := one_pow 2
```

`hc` がない場合、最初の例では目標 `0 ≤ c` が残りますが、`gcongr` はそれを証明できません。 $a \le b$ は負の $c$ に対して $ac \le bc$ を与えないので、これは正しいです。戦術 `bound` は、`gcongr`、`positivity`、およびセクション 7.5 の `aesop` による検索を組み合わせたものです。たとえば、$0 \le x \le y$ から $x^n \le y^n$ が証明されます。

::: check chk:auto-inequalities
1. $x \le 2$、$y \le 3$、$x + y \ge 6$ の証明書を手動で検索します。
2. `ℝ` に関して、`linarith` は $x + 2y \le 4$ と $3x - y \le 2$ から `x ≤ 8 / 7` を証明しますが、`x ≤ 1` は証明しません。 `x ≤ 1` の証明書が存在しないのはなぜですか?それを示すポイントをあげてください。
3. `positivity` が `0 < x ^ 2` では失敗するのに、`0 < x ^ 2 + 1` では成功するのはなぜですか?
:::
