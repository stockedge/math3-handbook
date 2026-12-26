---
title: ペアの商としての有理数
---

$\mathbb{Z}$ では、方程式 $2x = 1$ には解がありません。修理は@sec:integer-pairsの計画に従います。整数のペア $(a, b)$ と $b \neq 0$ は、分数 $a/b$ を表します。多くのペアは同じ分数を表します。$(1, 2)$、$(2, 4)$、および $(-3, -6)$ はすべて $\frac12$ を表します。条件 $a/b = c/d$ は除算を使用しますが、まだ使用していないため、$ad = bc$ と書きます。

## 商セット

::: definition def:rat-pair (ペアのクラスとしての有理数)
$\mathbb{Z}^{*}$ を 0 以外の整数のセットとします。$\mathbb{Z} \times \mathbb{Z}^{*}$ では、$(a, b) \sim (c, d)$ は $ad = bc$ を意味します。有理数は商集合 $\mathbb{Q} = (\mathbb{Z} \times \mathbb{Z}^{*})/{\sim}$ の要素です。 $(a, b)$ のクラスには、$\frac{a}{b}$ または $a/b$ と書きます。
:::

この関係は、$ab = ba$ であるため帰納的であり、$ad = bc$ が $cb = da$ を与えるため対称的です。推移性については、$ad = bc$ および $cf = de$ とします。最初の式に $f$ を乗算し、2 番目の式を使用します。
$$ adf = bcf = bde . $$
つまり、$d(af - be) = 0$。 $d \neq 0$ なので、@prop:nq-int-rules のパート 3 は $af - be = 0$、つまり $(a, b) \sim (e, f)$ になります。

この証明には$d \neq 0$が必要で、これが「0で割らない」というルールの理由です。 $(0, 0)$ のペアを許可すると、$0 \cdot d = 0 \cdot c$ 以降のすべてのペアに関連付けられます。この場合、推移性によりすべてのペアが 1 つのクラスに入れられ、すべての分数が等しくなります。

@fig:rational-lines がクラスの写真を提供します。ペア $(a, b)$ を座標 $(b, a)$ の点として描画します。 $ad = bc$ は、傾き $a/b$ と $c/d$ が一致すると述べているため、2 つのペアの点が原点を通る 1 つの線上にある場合、これらのペアは同等です。したがって、有理数とは、格子点を通る垂直線以外の、原点を通る線です。クラスは、原点を持たない、線上の格子点の集合です。

::: figure fig:rational-lines {fig=f1-rational-lines width=0.55}
$(a, b)$ と $b \neq 0$ のペアは、点 $(b, a)$ として描画されます。各クラスは、原点を通る線上の格子点のセットです。色付きのポイント $(2, 1)$、$(4, 2)$、$(-2, -1)$、および $(-4, -2)$ はクラス $\frac12$ です。破線はクラス $1$ および $-\frac23$ です。
:::

## フィールドオペレーション

学校で習った分数のルールをコピーします。
$$ \frac{a}{b} + \frac{c}{d} = \frac{ad + bc}{bd}, \qquad \frac{a}{b} \cdot \frac{c}{d} = \frac{ac}{bd} . $$ {#eq:nq-rat-ops}
@prop:nq-int-rules のパート 3 では、新しい分母 $bd$ は 0 ではないため、右辺は $\mathbb{Z} \times \mathbb{Z}^{*}$ のペアのクラスになります。

::: proposition prop:rat-pair-field-ops (ℚでの現場作業)
1. @eq:nq-rat-ops の加算と乗算は明確に定義されています。
2. $0 = \frac01$ と $1 = \frac11$ では、@prop:nq-int-rules のルール 1、2、3 が $\mathbb{Q}$ にも当てはまります。
3. $x \neq 0$ を含む各 $x \in \mathbb{Q}$ には、$x \cdot x^{-1} = 1$ を含む逆の $x^{-1}$ があります。つまり、$x = \frac{a}{b}$ の場合は、$a \neq 0$ と $x^{-1} = \frac{b}{a}$ になります。
4. マップ $\mathbb{Z} \to \mathbb{Q}$、$a \mapsto \frac{a}{1}$ は単射的であり、和と積を保持します。
:::

::: proof
1. 最初のペアを変更し、2 番目のペアも同じようにします。 $(a, b) \sim (a', b')$ とすれば、$ab' = a'b$ になります。合計については、$(ad + bc, bd) \sim (a'd + b'c, b'd)$ を表示する必要があります。
$$ (ad + bc) \, b'd = (ab') \, d^2 + bb'cd = (a'b) \, d^2 + bb'cd = (a'd + b'c) \, bd . $$
製品については、$(ac, bd) \sim (a'c, b'd)$: $ac \cdot b'd = (ab') cd = (a'b) cd = a'c \cdot bd$ を表示する必要があります。

2. 各ルールは代表者に関しては$\mathbb{Z}$のルールとなります。たとえば、$0 \cdot 1 = b^2 \cdot 0$ 以降は $\frac{a}{b} + \frac{0}{1} = \frac{a \cdot 1 + b \cdot 0}{b \cdot 1} = \frac{a}{b}$、$\frac{a}{b} + \frac{-a}{b} = \frac{ab - ba}{b^2} = \frac{0}{b^2} = \frac01$ になります。 $(0, 1) \sim (1, 1)$ には $0 \cdot 1 = 1 \cdot 1$ が必要なので、$0 \neq 1$。

3. $a = 0$ の場合は、$0 \cdot 1 = b \cdot 0$ なので、$(a, b) \sim (0, 1)$ になります。したがって、$x \neq 0$ は $a \neq 0$ を与え、$(b, a)$ は $\mathbb{Z} \times \mathbb{Z}^{*}$ のペアになります。次に、$ab \cdot 1 = ba \cdot 1$から$\frac{a}{b} \cdot \frac{b}{a} = \frac{ab}{ba} = \frac11$です。

4. $\frac{a}{1} = \frac{a'}{1}$の場合は$a \cdot 1 = 1 \cdot a'$。そして$\frac{a}{1} + \frac{a'}{1} = \frac{a + a'}{1}$と$\frac{a}{1} \cdot \frac{a'}{1} = \frac{aa'}{1}$。
:::

::: lean prop:rat-pair-field-ops
:::

第 2 部と第 3 部の規則に従う加算と乗算を含むセットが体です。有理数は、この本の最初のフィールドです。前と同様に、整数 $a$ を $\frac{a}{1}$ で識別します。次に $\frac{a}{b} = a \cdot b^{-1}$ なので、分数 $\frac{a}{b}$ は商 $a \div b$ となり、表記は学校と一致します。 $bx = a$ と $b \neq 0$ の各方程式の解は $x = \frac{a}{b}$ になります。

## 順序と最低条件

各有理数には、$(a, b) \sim (-a, -b)$ 以降、正の 2 番目のエントリとのペアがあります。 $b > 0$ と $d > 0$ のペアの場合、次のようにします。
$$ \frac{a}{b} \leq \frac{c}{d} \quad \text{mean} \quad ad \leq bc . $$
これが適切に定義されているかどうかのチェックは、$\mathbb{Z}$ の場合と同様で、正の係数が不等式を維持することを使用します。この順序では、$\mathbb{Q}$ は順序付きフィールドになります。@prop:nq-int-rules のパート 4 のルールが適用されます。 2 つの有理数 $x < y$ の間に 3 つ目の有理数、平均 $\frac{x + y}{2}$ があります。したがって、$x$ の後には最小の正の有理数も次の有理数もありません。この場合、$\mathbb{Q}$ の順序は $\mathbb{N}$ (@prop:nq-nat-order のパート 1) の順序とは異なります。

::: proposition prop:nq-lowest-terms (最低条件)
各有理数には、$(a, b)$ と $b > 0$ および $\gcd(a, b) = 1$ のペアが 1 つだけあります。
:::

::: proof
$x = \frac{a}{b}$ を $b > 0$ とし、$g = \gcd(a, b)$ とします。次に、$ab' = ga'b' = a'b$ 以降、$a = ga'$ と $b = gb'$、$b' > 0$ と $\gcd(a', b') = 1$、そして $(a, b) \sim (a', b')$ です。一意性を高めるために、2 番目のエントリが正で gcd 1 が指定された $\frac{a}{b} = \frac{c}{d}$ とします。次に、$ad = bc$ になります。 $\gcd(a, b) = 1$ なので、第 8 章のベズーの恒等式では、整数 $u, v$ と $ua + vb = 1$ が与えられます。次に、$d = uad + vbd = ubc + vbd = b(uc + vd)$、つまり $b$ が $d$ を割ります。同様に、$d$ は $b$ を除算します。どちらも正なので、$b = d$、次に $a = c$ となります。
:::

## 10 進数の展開

長除算では、分数を小数として書き込みます。 $\frac17$ の場合、10 を 7 で割ります。桁は 1 で、余りは 3 です。30 を 7 で割ります。桁は 4 で、余りは 2 です。続けて、余りは $1, 3, 2, 6, 4, 5$ になり、再び 1 になります。そこから分裂を繰り返すので、
$$ \frac17 = 0.142857142857\ldots = 0.\overline{142857} , $$
ここで、バーは繰り返される数字のブロックを示します。 @fig:decimal-expansion は剰余をサイクルとして描画します。

::: figure fig:decimal-expansion {fig=f1-decimal-expansion width=0.42}
1 × 7 の長い除算。各円は剰余 $r$ です。 $r$ からの矢印は数字 $10r \operatorname{div} 7$ を運び、次の余り $10r \bmod 7$ につながります。 6 ステップ後に余り 1 が戻ってくるので、142857 という数字が永遠に繰り返されます。
:::

各ステップで、剰余 $r$ から数字 $10r \operatorname{div} q$ が得られ、次の剰余 $10r \bmod q$ が得られます。したがって、残りはその後のすべての数字を修正します。例の Go 関数は長い除算を実行し、剰余が返されると停止します。

```go file=examples/F1/decimals/decimals.go region=expand
// Expand gives the digits of p/q after the point, for 0 <= p < q, split into
// the part before the repeating block and the repeating block itself. A
// terminating decimal has the repeating block "0".
func Expand(p, q int) (head, block string) {
    digits := []byte{}
    seen := map[int]int{} // the remainder -> the place where it first came
    r := p
    for {
        if at, ok := seen[r]; ok { // r came before, at place at
            return string(digits[:at]), string(digits[at:])
        }
        seen[r] = len(digits)
        digits = append(digits, byte('0'+10*r/q)) // the next digit
        r = 10 * r % q                            // the next remainder
    }
}
```

このテストでは、たとえば、$\frac{1}{12} = 0.08\overline{3}$、$\frac{5}{22} = 0.2\overline{27}$、および $\frac{1}{17}$ に 16 桁のブロックがあるかどうかがチェックされます。

::: proposition prop:nq-decimal-repeats (分数の小数点の繰り返し)
$p, q$ を $0 \leq p < q$ の整数とします。長除算による $\frac{p}{q}$ の 10 進展開が繰り返されます。最大 $q$ 桁の後に、最大 $q - 1$ 桁のブロックが永久に繰り返されます。拡張が停止した場合、ブロックは $0$ になります。
:::

::: proof
除算の余り $r_0 = p, r_1, r_2, \dots$ は、$q$ 要素のセットである $\{0, 1, \dots, q - 1\}$ にあります。鳩の巣原理 (@cor:card-pigeonhole) により、$q + 1$ の余り $r_0, \dots, r_q$ のうち 2 つは等しくなります。たとえば、$r_i = r_j$ と $i < j \leq q$ です。各剰余は後のすべての桁と剰余を修正するため、桁の $i$ の位から $i$ から $j - 1$ の位のブロックで繰り返します。剰余の一部が 0 の場合、それ以降の桁はすべて 0 となり、拡張は停止します。剰余が 0 でない場合、剰余は $\{1, \dots, q - 1\}$ にあり、$q - 1$ 穴を含む同じ引数により、最大 $q - 1$ 桁のブロックが得られます。
:::

逆も成り立ちます。小数の繰り返しは分数の展開です。たとえば、$x = 0.\overline{27}$ の場合は $100x - x = 27$、したがって $x = \frac{27}{99} = \frac{3}{11}$ となります。 @exr:nq-decimals-rational は一般的に証明を求めます。無限小数が数値として何を意味するかは、限界に関する質問であり、N1 がそれ​​に答えます。ここでは、展開を長整数除算が書き込む数字のリストとして扱います。

::: check chk:nq-rat
1. $(2, -4) \sim (-1, 2)$ を示し、この有理数の最小項を与えます。
2. $\frac12 + \frac13$ と $\frac23 \cdot \frac94$ を @eq:nq-rat-ops で計算し、結果を最小項にします。
3. @fig:decimal-expansion を使用して、新たな除算を行わずに $\frac27$ の小数展開を書き留めます。
:::
