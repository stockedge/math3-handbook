---
title: 代数
---

$(a + b)^2$ を手動で展開するには、分配法則、可換性、類似項の集合を使用します。戦術 `ring` は、可換リング内の任意の式に対してこれを実行します。このセクションでは、その仕組みを説明し、フィールド、仮説の線形結合、およびグループの戦術を示します。

## リング

```lean
example (a b : ℝ) : (a + b) ^ 2 = a ^ 2 + 2 * a * b + b ^ 2 := by ring
example (a b : ℝ) : (a + b) * (a - b) = a ^ 2 - b ^ 2 := by ring
example (a b : ℕ) : (a + b) ^ 3 = a ^ 3 + 3 * a ^ 2 * b + 3 * a * b ^ 2 + b ^ 3 := by ring
example {R : Type*} [CommRing R] (a b : R) : (a + b) ^ 2 = a ^ 2 + 2 * a * b + b ^ 2 := by ring
```

`ring` は、すべての可換リング、および減算のない `ℕ` などのすべての可換半リングで機能します。方程式が偽の場合、`ring` は失敗し、両側の正規形が表示されます。

```text
example (a b : ℝ) : (a + b) ^ 2 = a ^ 2 + b ^ 2 := by ring
Try this:
  [apply] ring_nf

  The `ring` tactic failed to close the goal. Use `ring_nf` to obtain a normal form.

  Note that `ring` works primarily in *commutative* rings. If you have a noncommutative ring, abelian group or module, consider using `noncomm_ring`, `abel` or `module` instead.
error: unsolved goals
a b : ℝ
⊢ a * b * 2 + a ^ 2 + b ^ 2 = a ^ 2 + b ^ 2
```

左側からは、右側にはない $2ab$ という用語が読み取れます。戦術 `ring_nf` は、目標、または `ring_nf at h` による仮説をこの通常の形式に置き、そこに残します。

## 多項式の正規形

変数、整数、`+`、`-`、`*`、および定数指数を含むべき乗から構築されたすべての式は、単項式の合計と等しくなります。単項式は、係数と変数の積の積です。各積を分配法則で乗算し、各単項式の変数を固定順序で並べ替えて、等しい単項式の係数を加算します。係数 $0$ の単項式を削除し、単項式も固定順序で並べ替えます。結果は正規形であり、@fig:auto-ring-normal は 2 つの式についてそれを示しています。

::: figure fig:auto-ring-normal {fig=f4-auto-ring-normal width=1.0}
同じ正規形を持つ 2 つの式。各辺を乗算して単項式にし、その単項式を並べ替えて、等しい単項式を加算します。両側は $a^2 + 2ab + b^2$ を与えるため、すべての可換リングで等しくなります。
:::

::: proposition prop:auto-ring-normal-form (Equality by normal form) {lean="none: a statement about all commutative rings at once, proved with the polynomial ring"}
$e_1$ と $e_2$ を、変数 $x_1, \dots, x_n$、整数、加算、減算、乗算、および定数指数を伴う累乗から構築された式とします。次に、$e_1$ と $e_2$ が同じ正規形を持つ場合に限り、すべての可換環の変数のすべての値に対して $e_1 = e_2$ が成立します。
:::

::: proof
正規形を計算する各ステップでは、可換環の公理、つまり分配法則、結合性、可換性、または $0$ および $1$ の規則を使用します。したがって、すべての可換リングでは、変数のすべての値について、各式はその正規形と等しくなります。 $e_1$ と $e_2$ の正規形が同じ場合、すべての可換リングで $e_1 = e_2$ になります。

逆に、整数係数を持つ多項式のリング $\mathbb{Z}[x_1, \dots, x_n]$ を取得し、各変数に値 $x_i$ 自体を与えます。多項式は整数の係数を持つ単項式の有限和であり、各単項式で同じ係数を持つ 2 つの多項式は正確に等しくなります。通常の形式は、固定された順序で書かれた合計です。したがって、$e_1$ と $e_2$ の正規形が異なる場合、$e_1$ と $e_2$ は異なる多項式となり、$e_1 = e_2$ はこのリングで失敗します。
:::

したがって、`ring` は、可換環の方程式 (@def:auto-decision-procedure) の決定手順です。 2 つの正規形を計算し、それらが一致する場合、各辺が共通形に等しいという証明を構築します。次に、カーネルはこの証明をチェックします。標準形式は、`ring` が証明できないことも説明します。

- `ZMod 3` では、方程式 $a^3 = a$ はすべての $a$ に当てはまりますが、すべての可換リングには当てはまらないため、`ring` は失敗します。
- 可換でないリングでは、$(a + b)^2 = a^2 + ab + ba + b^2$ および `ring` は可換形式で失敗します。戦術 `noncomm_ring` はそのようなリングを処理します。
- フィールドでは、`ring` は $x^{-1}$ をほぼ新しい変数として扱います。 $x \ne 0$ が必要な $x \cdot x^{-1} = 1$ では失敗します。

## プログラム

プログラム `examples/F4/ringnf` は、整数の正規形を計算します。単項式は、$a^2 b$ の場合の `a*a*b` のように、繰り返しを含む、ソートされた変数のリストです。多項式は、単項式からゼロ以外の係数へのマップです。

::: algorithm alg:auto-ring-normal-form (多項式の正規形)
1. 式 $e$ が与えられた場合
2. $e$ が整数 $c$ の場合は、多項式 $\{1 \mapsto c\}$ を返し、$c = 0$ の場合は空のマップを返します。
3. $e$ が変数 $x$ の場合、$\{x \mapsto 1\}$ を返します
4. $e = e_1 + e_2$の場合、$e_1$と$e_2$の形式の係数を各単項式で追加し、ゼロを削除します
5. $e = e_1 \cdot e_2$ の場合、各項について $e_1$ 形式の $c_1 m_1$ および $e_2$ 形式の $c_2 m_2$
6. | $m$ を $m_1$ と $m_2$ の変数のソートされたリストにする
7. | $m$の係数に$c_1 c_2$を加算し、ゼロになったら削除
8. $e = e_1^k$ の場合、$e_1$ の形式のコピー $k$ を乗算します。
9. $e = -e_1$ または $e = e_1 - e_2$ の場合、必要に応じて係数を否定し、追加します
:::

6 行目は可換性が使用される唯一の場所です。つまり、積の変数がソートされます。囲碁では:

```go file=examples/F4/ringnf/ringnf.go region=mul
// Mul returns p * q. The product of two monomials joins their lists of
// variables and sorts the result; this is where commutativity is used.
func Mul(p, q Poly) Poly {
    r := Poly{}
    for k1, c1 := range p {
        for k2, c2 := range q {
            var vs []string
            if k1 != "" {
                vs = append(vs, strings.Split(k1, "*")...)
            }
            if k2 != "" {
                vs = append(vs, strings.Split(k2, "*")...)
            }
            sort.Strings(vs)
            r.addTerm(Mono(vs).key(), new(big.Int).Mul(c1, c2))
        }
    }
    return r
}
```

`String` メソッドは単項式を次数の順に記述するため、形式の比較が簡単です。テストでは、$(a + b)(a - b) + b^2$ が `a^2` を与えること、$(a + b + c)^4$ と $(c + b + a)^4$ が同じ形式を与えること、$(a - b)^2$ と $(b - a)^2 + 1$ が異なる形式を与えることを確認します。 $(a + b + c)^6$ の形式には 28 個の単項式があり、$a^2 b^2 c^2$ の係数は 90 です。これは、6 つの因数のうちどの 2 つが $a$ を与え、残りの 2 つが $b$ を与えるかを選択する方法の数です。

Mathlib の `ring` も同様に動作します。その標準形式は、係数として数値を使用したアトムのべき乗の積の合計です。ここで、アトムは、リング操作によって構築されない部分項です。各ステップの証明を同時に生成します。サイズ $s$ の形式では、$s$ とともに増大する時間がかかり、セクション 7.6 でそれが測定されます。

## フィールド

フィールドでは、仮説 $x \ne 0$ を使用して分母をクリアできます。 `field_simp` 戦術は、非ゼロであることを証明できる分母を乗算し、除算のない方程式を残します。

```lean
example (x : ℝ) (hx : x ≠ 0) : (x ^ 2 + x) / x = x + 1 := by field_simp
example (a b c d : ℝ) (hb : b ≠ 0) (hd : d ≠ 0) :
    a / b + c / d = (a * d + b * c) / (b * d) := by field_simp
```

ここで`field_simp`はゴール自体を閉じます。除算を行わずに式を残す場合は、その後に `ring` と記入してください。 `hx`がないと、`field_simp`は$x$をクリアできず、ゴールの`x * (x + 1) / x = x + 1`から外れてしまいます。

## 仮説の線形結合

$x + y = 3$ と $x - y = 1$ から、$x = 2$ が得られます。方程式を追加して 2 で割ります。戦術 `linear_combination` は、この組み合わせを取得し、残りを `ring` でチェックします。

```lean
example (x y : ℝ) (h1 : x + y = 3) (h2 : x - y = 1) : x = 2 := by
  linear_combination (h1 + h2) / 2
```

まさに、$e$ が $a = b$ の証明であり、`ring` によって $l - r - (a - b) = 0$ が成り立つとき、`linear_combination e` は目標 $l = r$ を証明します。係数は数値だけでなく、任意の式を使用できます。 $xy = 1$ と $x = 2$ から、2 番目の方程式の係数 $y$ を含む $y = 1/2$ が得られます。

```lean
example (x y : ℝ) (h : x * y = 1) (hx : x = 2) : y = 1 / 2 := by
  linear_combination (h - y * hx) / 2
```

ここでは $(xy - 1) - y(x - 2) = 2y - 1$ で、半分は $y - 1/2$ です。組み合わせが間違っていると、`linear_combination` は `ring` が閉じることができなかったものを示します。

```text
example (x y : ℝ) (h1 : x + y = 3) (h2 : x - y = 1) : x = 2 := by
  linear_combination h1 + h2
error: ring failed, ring expressions not equal
x y : ℝ
h1 : x + y = 3
h2 : x - y = 1
⊢ 2 - x = 0
```

残りは $x - 2 - (2x - 4) = 2 - x$ ですが、$0$ ではありません。係数は $1/2$ でなければなりません。第 2 章の A1 の消去と同様に係数を手動で見つけ、`ring` がそれらをチェックします。

## グループ

戦術 `abel` は可換加法群の方程式を証明し、`group` は群の公理から導かれる方程式を証明します。

```lean
example {G : Type*} [AddCommGroup G] (a b c : G) : a + b - (c + a) = b - c := by abel
example {G : Type*} [Group G] (a b : G) : a * b * b⁻¹ * a⁻¹ = 1 := by group
```

可換でない群では、一般に $a b a^{-1} b^{-1} = 1$ は false であり、`group` は目標 `a * b * a ^ (-1) * b ^ (-1) = 1` を離れます。これは正しいです。目標は A3 の整流子です。これは、$a$ と $b$ が交換する場合にのみ $1$ になります。

::: check chk:auto-algebra
1. `ring` は `ZMod 2` で $(a + b)^2 = a^2 + 2ab + b^2$ を証明しますか?そこで $(a + b)^2 = a^2 + b^2$ が真実であることが証明されますか?
2. $2x + y = 3$ と $x + y = 2$ から $x = 1$ を証明する `linear_combination` の係数を見つけます。
3. なぜ `field_simp` には仮説 $x \ne 0$ が必要で、なぜそれを目標内で単独で見つけられないのでしょうか?
:::
