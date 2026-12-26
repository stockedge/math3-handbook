---
title: 算術におけるコーディングシーケンス
---

@prop:inc-derivation-check のプログラムは、有限シーケンス (数式のシンボルのシーケンスやツリーのノード) を操作します。 $\mathcal{L}_A$ の式は、$0$、$S$、$+$、$\cdot$、$<$ という数字についてのみ語っています。 $p_i^{a_i + 1}$ にはべき乗の記号がなく、「数列がある」と言う直接的な方法もありません。ゲーデルの $\beta$ 関数はこの問題を解決します。任意の長さの有限シーケンスを 2 つの数値でコード化し、$+$ と $\cdot$ でのみ定義されます。

::: definition def:inc-beta (ゲーデルのβ関数)
**ゲーデルの $\beta$ 関数** は、次の関数 $\beta : \mathbb{N}^3 \to \mathbb{N}$ です。
$$ \beta(c, d, i) = \text{the remainder of } c \text{ divided by } 1 + (i + 1) d . $$
:::

::: lean def:inc-beta
:::

$\beta$ のグラフは、$\mathfrak{N}$ で有界式によって定義されます。以下の式 $B(c, d, i, w)$ は、$w = \beta(c, d, i)$ を示します。
$$ w < S(S(i) \cdot d) \wedge \exists q < S(c) \; \bigl( c = q \cdot S(S(i) \cdot d) + w \bigr) . $$
@prop:pa-delta-zero-absolute、$\mathsf{Q}$により、$B$の各インスタンスを数字で決定します。

::: theorem thm:inc-beta (β 補題)
自然数の有限シーケンス $a_0, a_1, \dots, a_k$ ごとに、$i \leq k$ ごとに $c, d \in \mathbb{N}$ と $\beta(c, d, i) = a_i$ が存在します。
:::

::: proof
$s$ を $k, a_0, \dots, a_k$ の最大の数値とし、$d = s!$ とします。 $i \leq k$ には $m_i = 1 + (i + 1) d$ を入れます。

まず、$m_i$ はペアごとに互いに素です。 $i < j \leq k$ とし、素数 $p$ が $m_i$ と $m_j$ を除算するとします。次に、$p$ が除算します
$$ (j + 1) m_i - (i + 1) m_j = (j + 1) - (i + 1) = j - i . $$
したがって、$p \leq j - i \leq k \leq s$、$p$ は $s! = d$ を除算します。しかし、$p$ は $m_i = 1 + (i + 1) d$ を除算するため、$p$ は $1$ を除算しますが、これは誤りです。

2 番目は、$i$ ごとに $a_i \leq s \leq d < m_i$ です。中国の剰余定理 (@thm:chinese-remainder) を $k$ 回適用すると、各 $i \leq k$ に対して $c \equiv a_i \pmod{m_i}$ を含む $c$ が得られます。 $0 \leq a_i < m_i$ なので、$c$ を $m_i$ で割った余りは $a_i$、つまり $\beta(c, d, i) = a_i$ になります。
:::

::: lean thm:inc-beta
:::

証明の $d$ は、必要な値よりもはるかに大きいことがよくあります。シーケンス $3, 1, 4, 1, 5$ の場合、証明には $s = 5$ と $d = 120$、および法 $121, 241, 361, 481, 601$ が使用されます。しかし、$d = 6$ も機能します。モジュライ $7, 13, 19, 25, 31$ はペアごとに互いに素であり、エントリよりも大きくなります。 @fig:inc-beta はデコードを示します。

::: figure fig:inc-beta {fig=f2-inc-beta width=0.95}
シーケンス $3, 1, 4, 1, 5$ は、2 つの数値 $c = 763\,101$ および $d = 6$ によってコード化されます。 $i$ 番目のエントリは、$c$ を $1 + (i + 1) d$ で割った余りであるため、5 つの係数は $7, 13, 19, 25, 31$ になります。数値 $c$ は、中国の剰余定理によって求められる、これら 5 つの剰余を持つ最小の数です。
:::

::: algorithm alg:inc-beta (β関数のパラメータ)
入力: シーケンス $a_0, \dots, a_k$。出力: $c$ および $d$、$i \leq k$ の場合は $\beta(c, d, i) = a_i$。

1. $s$ を $k, a_0, \dots, a_k$ と $d = s!$ の最大値とします。
2. $c = 0$ と $M = 1$ をさせます
3. $i = 0, 1, \dots, k$ の場合: $m = 1 + (i + 1) d$ にします。 $M$ モジュロ $m$ の逆関数を使用して、$c + t M \equiv a_i \pmod{m}$ で $t < m$ を見つけます。 $c$ を $c + t M$ に、$M$ を $M m$ に置き換えます。
4. $c$ と $d$ を返します
:::

$i$ のステップ 3 の後、数値 $c$ にはモジュライ $m_0, \dots, m_i$ の正しい剰余があり、$M$ がその積になります。 $M$ と $m$ が互いに素であるため、逆が存在します。これは、@thm:chinese-remainder が一度に 1 つのモジュールで実行されたことの証明です。

```go file=examples/F2/godel/beta.go region=beta

// FindBeta returns c and d with β(c, d, i) = a[i] for each i, as in the proof of Theorem thm:inc-beta. It takes
// d = s! for s the largest of k and the entries, where a has k + 1 entries, so that the moduli 1 + (i + 1)d are
// pairwise coprime and larger than the entries. Then the Chinese remainder theorem gives c below their product.
func FindBeta(a []int64) (c, d *big.Int) {
    s := int64(len(a) - 1)
    for _, x := range a {
        s = max(s, x)
    }
    d = big.NewInt(1)
    for j := int64(2); j <= s; j++ {
        d.Mul(d, big.NewInt(j))
    }
    c, M := big.NewInt(0), big.NewInt(1) // c solves the congruences for the entries so far, modulo M
    for i, x := range a {
        m := new(big.Int).Mul(big.NewInt(int64(i)+1), d)
        m.Add(m, big.NewInt(1))
        // Find c' = c + tM with c' ≡ x (mod m): t = (x − c)·M⁻¹ mod m.
        t := new(big.Int).Sub(big.NewInt(x), c)
        t.Mul(t, new(big.Int).ModInverse(M, m))
        t.Mod(t, m)
        c.Add(c, t.Mul(t, M))
        M.Mul(M, m)
    }
    return c, d
}
```

テストは、最大 $20$ のエントリを含む最大 $3$ の長さの各シーケンスに対して @alg:inc-beta を実行し、$4$ から $6$ までの長さの $3000$ のランダム シーケンスに対して @alg:inc-beta を実行し、$\beta$ で各エントリをチェックします。

## 加算と乗算を伴う再帰

$\beta$ 補題は、式に「これらの特性を持つ有限数列が存在する」と表現させます。再帰によって定義された関数は一連の計算の終了時の値であるため、そのグラフは定義可能になります。たとえば、$a_0 = 1$、$i < x$ の $a_{i + 1} = 2 a_i$、および $a_x = y$ を含むシーケンス $a_0, \dots, a_x$ がある場合に限り、$y = 2^x$ は $\mathfrak{N}$ に保持されます。 @thm:inc-beta により、これは次の場合にのみ当てはまります。
$$ \exists c \, \exists d \; \Bigl( B(c, d, 0, \bar{1}) \wedge \forall i < x \; \exists w < S(c) \; \bigl( B(c, d, i, w) \wedge B(c, d, S(i), w + w) \bigr) \wedge B(c, d, x, y) \Bigr) $$
$x$ および $y$ では true です。同じメソッドで、$p_i$、コード $\langle a_1, \dots, a_k \rangle$、および @prop:inc-derivation-check のプログラムの各ステップを定義します。量化子 $\exists w$ は $\beta(c, d, i) \leq c$ であるため、有界です。したがって、式は $\theta$ が境界付けされた $\exists c \, \exists d \; \theta$ の形式になり、$\mathfrak{N}$ では $\Sigma_1$ 式 $\exists e \; \theta'$ と同等になります。ここで、$e$ は $c$ と $d$ を境界付けします。 @sec:inc-representable には次のことが記載されています。

::: check chk:inc-beta
1. $i = 0, 1, 2, 3$ の $\beta(100, 2, i)$ を計算します。
2. @thm:inc-beta の証明には、$i$ ごとに $s \geq a_i$ だけでなく、$s \geq k$ が必要なのはなぜですか?
3. $\mathfrak{N}$ のセット $\{(x, y) : y = x!\}$ を定義する式を、$2^x$ の式のスタイルで記述します。
:::
