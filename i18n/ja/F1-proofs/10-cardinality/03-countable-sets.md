---
title: 可算集合
---

冒頭のホテルは自然数ごとに1部屋ずつあります。 1 部屋につき 1 人のゲストはどのグループに当てはまりますか?有限集合は適合し、$\mathbb{N}$ も適合します。 @ex:card-integers は $\mathbb{Z}$ をホテルに入れます。このセクションでは、$\mathbb{N} \times \mathbb{N}$ と $\mathbb{Q}$ も同様に適合することを示しています。適合する集合は最小の無限集合であり、要素をシーケンス内にリストできる集合です。

## 可算と可算無限

::: definition def:countable (可算集合)
$A \approx \mathbb{N}$ の場合、集合 $A$ は **可算無限** です。集合は、有限であるか可算無限である場合、**可算**です。
:::

全単射 $f \colon \mathbb{N} \to A$ は、各要素が 1 回だけ出現する $A$ の要素のリスト $f(0), f(1), f(2), \dots$ です。したがって、可算無限集合とは、要素をシーケンスとしてリストできる集合です。 @ex:card-even-numbers と @ex:card-integers により、偶数と整数は可算無限になります。本によっては、可算無限集合に対してのみ「可算」という言葉を使用しており、「数えられる」と言う本もあります。この本では、可算集合には有限集合が含まれます。

最初の事実は、$\mathbb{N}$ には、より小さいサイズの無限のサブセットがないということです。

::: lemma lem:card-subset-nat (自然数の無限の部分集合)
$\mathbb{N}$ の各無限サブセット $S$ は可算無限です。したがって、$\mathbb{N}$ の各サブセットは可算です。
:::

::: proof
$S$ の要素を昇順にリストします。適切な順序付けの原則 (@thm:well-ordering) により、$\mathbb{N}$ の空でない各サブセットには最小要素が含まれます。再帰によって $s \colon \mathbb{N} \to S$ を定義します。
$$ s(0) = \min S, \qquad s(k + 1) = \min \{x \in S \mid x > s(k)\} . $$
2 番目の式のセットは空ではありません。そうでない場合、$S \subseteq \{0, 1, \dots, s(k)\}$ および $S$ は @prop:card-subset-finite によって有限になります。したがって、$s$ が定義され、$k$ ごとに $s(k) < s(k + 1)$ が定義されます。したがって、$s$ は厳密に増加しており、単射的です。誘導により、$k$ごとに$s(k) \geq k$。

$s$ が全射であることを証明するには、$x \in S$ とします。 $s(x) \geq x$ 以降、$s(k) \geq x$ を含む最小の $k$ が存在します。 $k = 0$なら$s(0) = \min S \leq x$、つまり$s(0) = x$。 $k > 0$ の場合、$k$ の選択により $s(k - 1) < x$ となるため、$x$ は集合 $\{y \in S \mid y > s(k - 1)\}$ 内にあり、その最小要素は $s(k)$ になります。したがって、$s(k) \leq x$、そして $s(k) = x$ となります。したがって、$s$ は全単射であり、$S \approx \mathbb{N}$ です。
:::

::: lean lem:card-subset-nat
:::

## 可算集合に対する 3 つのテスト

集合が可算であることを証明するために、全単射は必要ありません。 $\mathbb{N}$ への注入で十分であり、要素が繰り返される可能性のあるリストでも十分です。

::: proposition prop:countable-iff-injection (可算の 3 つの形式)
セット $A$ の場合、以下は同等です。

1. $A$ は可算です。
2. 単射関数 $f \colon A \to \mathbb{N}$ があります。
3. $A$ が空であるか、全射関数 $g \colon \mathbb{N} \to A$ があります。
:::

::: proof
(1) は (2) を意味します。 $A$ が可算無限である場合、全単射 $A \to \mathbb{N}$ は単射的です。 $A$ が有限の場合は、全単射 $u \colon A \to \{1, \dots, n\}$ を取得します。 $\mathbb{N}$ への関数としては単射的です。

(2) は (1) を意味します。関数 $f$ は、$A$ からそのイメージ $f(A)$ ($\mathbb{N}$ のサブセット) への全単射です。 @lem:card-subset-nat により、$f(A)$ は有限または $f(A) \approx \mathbb{N}$ になります。最初のケースでは、$A$ は有限であり、2 番目のケースでは、@prop:card-equinumerous-equivalence による $A \approx \mathbb{N}$ です。

(1) は (3) を意味します。 $A$ が可算無限である場合、全単射 $\mathbb{N} \to A$ は全射です。 $A$ を有限で空ではないものとし、全単射 $h \colon \{1, \dots, n\} \to A$、ここで $n \geq 1$ とします。 $1 \leq k \leq n$ には $g(k) = h(k)$、$k = 0$ と $k > n$ には $g(k) = h(1)$ を定義します。次に、$g$ は $h$ の各値を取るため、全射になります。

(3) は (2) を意味します。 $A$ が空の場合、空の関数は単射関数です。それ以外の場合は、$g \colon \mathbb{N} \to A$ を全射的とします。 $a \in A$ の場合、セット $g^{-1}(\{a\})$ は $\mathbb{N}$ の空ではないサブセットであるため、@thm:well-ordering による最小要素を持ちます。 $f(a)$ をこの最小要素とします。次に、$a \in A$ ごとに $g(f(a)) = a$ になります。したがって、$g$ は $f$ の左逆行列であり、$f$ は @prop:left-inverse-injective による単射です。
:::

形式 (3) はリスト形式です。 $g(0), g(1), g(2), \dots$ は、各要素が少なくとも 1 回出現する $A$ の要素のリストです。証明の最後のステップでは繰り返しを削除します。各要素はリストの最初の位置に保持されます。この「最初の場所」の選択は規則であるため、証明には選択公理は必要ありません。

::: corollary cor:card-subset-countable (可算集合の部分集合)
可算集合の各部分集合は可算です。
:::

::: proof
$S \subseteq A$ と $f \colon A \to \mathbb{N}$ を単射法とします。すると、$S$ に限定された $f$ は単射法なので、$S$ は @prop:countable-iff-injection で数えられます。
:::

::: corollary cor:card-image-countable (可算集合の画像)
$A$ を可算、$f \colon A \to B$ を全射とする。すると、$B$ は可算になります。
:::

::: proof
$A$ が空の場合、$B$ も空です。それ以外の場合は、射出 $g \colon \mathbb{N} \to A$ が発生します。この場合、$f \circ g \colon \mathbb{N} \to B$ は @prop:comp-surjective によって全射なので、$B$ は @prop:countable-iff-injection によって可算になります。
:::

## 自然数のペア

セット $\mathbb{N} \times \mathbb{N}$ は $\mathbb{N}$ より大きく見えます。これは、各行に $\mathbb{N}$ のコピーが 1 つあるグリッド全体です。行 $m = 0$ を最初にリストすると、2 行目に到達することはありません。秘訣は、@fig:pairing-zigzag のように、対角線に沿ってグリッドをリストすることです。対角線の $m + n = d$ は、$d + 1$ ペア $(d, 0), (d - 1, 1), \dots, (0, d)$ を保持します。その前の対角線は $1 + 2 + \dots + d$ ペアを保持します。しましょう
$$ T(d) = 0 + 1 + 2 + \dots + d = \frac{d(d + 1)}{2} , $$
三角数 $0, 1, 3, 6, 10, 15, \dots$、作: @prop:gauss-sum。次に、対角線の $d$ はリストの $T(d)$ の位置から始まり、$(m, n)$ は $T(m + n) + n$ の位置にあります。

::: figure fig:pairing-zigzag {fig=f1-pairing-zigzag width=0.62}
カントールのペアリング。ペア $(m, n)$ は、座標 $m$ および $n$ の点に位置し、その番号はリスト内の位置です。リストは、対角線 $m + n = 0, 1, 2, \dots$ に沿って、それぞれ $m$ の軸から $n$ の軸まで続きます。 $(3, 4)$ のペアの番号は $T(7) + 4 = 32$ です。
:::

::: proposition prop:card-pairing (カントールペアリング)
関数 $\pi \colon \mathbb{N} \times \mathbb{N} \to \mathbb{N}$、$\pi(m, n) = T(m + n) + n$ は全単射です。したがって、$\mathbb{N} \times \mathbb{N}$ は可算無限です。
:::

::: proof
$d \in \mathbb{N}$ の場合、$B_d$ を自然数 $p$ と $T(d) \leq p < T(d + 1)$ のブロックとします。 $T(d + 1) = T(d) + d + 1$ なので、ブロック $B_d$ は $d + 1$ 番号 $T(d), T(d) + 1, \dots, T(d) + d$ を保持します。 $T(0) = 0$ と $T$ は厳密に増加しているため、ブロックは互いに素であり、各自然数 $p$ はちょうど 1 つのブロック、つまり $T(d) \leq p$ を持つ最大の $d$ のブロック $B_d$ 内にあります。

$m + n = d$ の場合、$0 \leq n \leq d$ となるため、$\pi(m, n) = T(d) + n$ は $B_d$ 内にあります。

単射: $\pi(m, n) = \pi(m', n') = p$ にしましょう。次に、$p$ は $B_{m + n}$ と $B_{m' + n'}$ の中にあるため、$m + n = m' + n' = d$ になります。次に$n = p - T(d) = n'$、$m = d - n = m'$。

全射: $p \in \mathbb{N}$ とし、$B_d$ をそのブロックとします。 $\{0, \dots, d\}$ と $m = d - n \geq 0$ にある $n = p - T(d)$ を置きます。続いて$\pi(m, n) = T(d) + n = p$。
:::

::: example ex:card-pairing-compute (手動でペアリングする)
$(3, 4)$ の場合: $d = 7$ と $T(7) = 28$、つまり $\pi(3, 4) = 28 + 4 = 32$。反対方向は、$p = 100$ に乗ります。 100 に近い三角数は $T(13) = 91$ と $T(14) = 105$ であるため、$p$ はブロック $B_{13}$ 内にあります。次に、$n = 100 - 91 = 9$ と $m = 13 - 9 = 4$、つまり $\pi(4, 9) = 100$ です。
:::

全射の証明は、$\pi$ の逆数を計算する方法です。順番に $d = 0, 1, 2, \dots$ を試して、$p$ のブロックを見つけます。

::: algorithm alg:pairing (カントールペアリングとその逆ペア)
1. $\pi(m, n)$ を計算するには: $d = m + n$ にして、$d(d + 1)/2 + n$ を返します。
2. $p$ で逆数を計算するには: let $d = 0$
3. 一方、$(d + 1)(d + 2)/2 \leq p$
4. | $d = d + 1$
5. $n = p - d(d + 1)/2$ と $m = d - n$ をさせ、$(m, n)$ を返します
:::

このボリュームの Go プログラムは、次のアルゴリズムに従って 1 行ずつ実行されます。

```go file=examples/F1/pairing/pairing.go region=pair
d := m + n           // the diagonal of (m, n)
return d*(d+1)/2 + n // the places of the earlier diagonals, then n
```

```go file=examples/F1/pairing/pairing.go region=unpair
d := uint64(0)
for (d+1)*(d+2)/2 <= p { // the diagonal d+1 starts at or before p
    d++
}
n = p - d*(d+1)/2 // the place of p on its diagonal
m = d - n
return m, n
```

$T(d)$ は $d^2/2$ に近いため、ループは約 $\sqrt{2p}$ 回実行されます。大きな数のプログラムは、代わりに平方根から $d$ を計算します (@exr:card-pairing-compute)。

## 有理数

::: theorem thm:rationals-countable (有理数は可算です)
集合 $\mathbb{Q}$ は可算無限です。
:::

::: proof
$P = \{1, 2, 3, \dots\}$ にしましょう。関数 $q \colon \mathbb{Z} \times P \to \mathbb{Q}$、$q(a, b) = a / b$ は、各有理数が整数の分数と正の整数であるため、全射的です。集合 $\mathbb{Z} \times P$ は可算無限です。@ex:card-integers の全単射 $z \colon \mathbb{N} \to \mathbb{Z}$ では、関数 $(m, n) \mapsto (z(m), n + 1)$ は $\mathbb{N} \times \mathbb{N}$ から $\mathbb{Z} \times P$、および @prop:card-pairing による $\mathbb{N} \times \mathbb{N} \approx \mathbb{N}$ の全単射です。したがって、$\mathbb{Q}$ は @cor:card-image-countable によって数えられます。 $\mathbb{N} \subseteq \mathbb{Q}$以降は@prop:card-nat-infiniteで無限になります。可算無限集合は可算無限です。
:::

$\frac12 = \frac24 = \frac36$ と @prop:countable-iff-injection では繰り返しが削除されるため、証明では各有理数が何度もリストされます。 @fig:rationals-grid は、正の有理数に対して同じことを手動で行います。列 $a$ と行 $b$ に $a/b$ を書き込み、対角線に沿って進み、最下位項以外の各分数をスキップします。リストが始まります
$$ 1, \ \tfrac12, \ 2, \ 3, \ \tfrac13, \ \tfrac14, \ \tfrac23, \ \tfrac32, \ 4, \ 5, \ \tfrac15, \ \dots $$
$r_1, r_2, r_3, \dots$ がこのリストの場合、$0, r_1, -r_1, r_2, -r_2, \dots$ は $\mathbb{Q}$ のすべてを、各番号を 1 回ずつリストします。

::: figure fig:rationals-grid {fig=f1-rationals-grid width=0.62}
正の分数 $a/b$。上部が $a$、下部が $b$ です。パスは対角線 $a + b = 2, 3, 4, \dots$ を歩き、各分数を最小項に取ります。 $\frac22$ や $\frac42$ などの灰色の部分は以前のものの繰り返しであり、パスはそれらをスキップします。
:::

これはカントールが 1874 年 [@cantor1874] で発見した驚きです。任意の 2 つの有理数の間には他に無限に多くの数があるため、$\mathbb{Q}$ は要素が遠く離れている $\mathbb{N}$ よりもはるかに大きく見えます。しかし、ライン上の順序はセットのサイズには影響しません。根拠のリストが行内を行ったり来たりします。

## 繰り返しのないリスト: Calkin-Wilf ツリー

グリッドでは、各ステップで最低項のテストが必要です。 2000 年に、ニール カルキンとハーバート ウィルフは、まったく繰り返しのない肯定有理数のリスト [@calkin2000] を発見しました。ツリーを構築します。ルートは $\frac11$ で、各分数 $\frac ab$ には 2 つの子 (左側に $\frac{a}{a + b}$、右側に $\frac{a + b}{b}$) があります。 @fig:calkin-wilf-tree は最初の 4 つのレベルを示します。

::: figure fig:calkin-wilf-tree {fig=f1-calkin-wilf-tree width=1.0}
Calkin-Wilf ツリーの最初の 4 レベル。 $\frac ab$ の左側の子は $\frac{a}{a + b}$ (1 未満) で、右側の子は $\frac{a + b}{b}$ (1 より大きい) です。左から右にレベルごとに読み取ると、ツリーには各正の有理数が 1 回だけリストされます。
:::

::: proposition prop:card-calkin-wilf (カルキン・ウィルフの木)
Calkin-Wilf ツリー内の各分数は最低項であり、各正の有理数はツリー内に 1 回だけ現れます。
:::

::: proof
最低条件。ルート $\frac11$ は最低条件です。 $\frac ab$ を最低条件にします。 $a$ と $a + b$ の公約数は $(a + b) - a = b$ を割るので、$a$ と $b$ の両方を割ると 1 になります。 したがって、$\frac{a}{a + b}$ は最低の条件であり、$\frac{a + b}{b}$ も同様に最低の条件になります。レベルでの帰納法により、ツリーの各部分は最低項になります。

それぞれの理性が現れます。 $\frac ab$ を最低の条件で $a, b \geq 1$ とします。 $a + b$ (@thm:strong-induction) では強力な誘導を使用します。 $a = b$ の場合は $a = b = 1$、$\frac11$ がルートになります。 $a < b$ の場合、$\frac{a}{b - a}$ が最小値 ($a$ と $b - a$ の公約数で $b$ を割る) となり、合計の小さい方の $b$ になります。仮説によれば、それはツリーに表示され、その左の子は $\frac{a}{a + (b - a)} = \frac ab$ です。 $a > b$ の場合、同様に $\frac{a - b}{b}$ が表示され、その右の子が $\frac ab$ になります。

各理性は 1 回ずつ表示されます。左の子 $\frac{a}{a + b}$ は 1 未満、右の子 $\frac{a + b}{b}$ は 1 より大きく、ルートは 1 に等しい。したがって、$\frac11$ はルートにのみ表示され、1 未満の分数は左の子としてのみ表示され、1 を超える分数は右の子としてのみ表示されます。ある分数がツリーの 2 か所に出現し、$a + b$ ができるだけ小さい 1 つ $\frac ab$ を取るとします。 $\frac11$ではありません。 $a < b$と言います。次に、両方の場所に子が残り、その親は両方とも $\frac{a}{b - a}$ を保持します。 1 つの場所に 1 人の子供が残っているため、2 つの親は別の場所にあります。したがって、$\frac{a}{b - a}$ が 2 回表示され、合計が小さい方の $b$ になります。これは、$\frac ab$ の選択と矛盾します。ケース $a > b$ も同じで、右側の子が付いています。
:::

ツリーをレベルごとに読み取ります: $\frac11, \frac12, \frac21, \frac13, \frac32, \frac23, \frac31, \frac14, \frac43, \frac35, \dots$ これは、$\mathbb{N}$ から正の有理数への全単射です。それを計算するには、リストを保存します。ルートから始めて、リストの各部分の 2 つの子を順番に最後に置きます。

::: algorithm alg:calkin-wilf (Calkin-Wilf リストの最初の n 個の正の有理数)
1. リストを $\frac11$ とし、$i = 0$ とします。
2. 一方、リストのエントリは $n$ 未満です
3. | $\frac ab$ をリストのエントリ $i$ にします
4. | $\frac{a}{a + b}$、次に $\frac{a + b}{b}$ をリストの最後に置きます
5. | $i = i + 1$
6. リストの最初の $n$ エントリを返します
:::

```go file=examples/F1/calkinwilf/calkinwilf.go region=levels
list := []Frac{{1, 1}} // the root
for i := 0; len(list) < n; i++ {
    a, b := list[i].A, list[i].B
    list = append(list, Frac{a, a + b}, Frac{a + b, b}) // the children of list[i]
}
return list[:n]
```

プログラムのテストでは、上記の最初の 10 個の分数がチェックされ、最初の 4095 エントリで分数の繰り返しがないこと、および $a + b \leq 13$ を含む最下位の各分数 $\frac ab$ が表示されるかどうかがチェックされます。

::: pitfall pit:card-list-order
可算セットのリストは、セットの順序を尊重する必要はありません。有理数には最小の正の要素がないため、それらのリストを昇順にすることはできません。セットが可算であることを証明するには、リストが増加していると仮定してはなりません。
:::

::: pitfall pit:card-row-by-row
$\mathbb{N} \times \mathbb{N}$ を 1 行ずつリストすると、$(0, 0), (0, 1), (0, 2), \dots$ は $(1, 0)$ に到達しないシーケンスになります。したがって、$\mathbb{N} \times \mathbb{N}$のリストではありません。各要素は、ある有限の場所に出現する必要があります。
:::

::: check chk:card-countable
1. $\pi(2, 5)$ を計算し、20 の位置にあるペアを見つけます。
2. Calkin-Wilf ツリーで $\frac57$ の親を検索し、その親をルートまで順に検索します。
3. 正の奇数の集合が可算であるのはなぜですか?
:::
