---
title: ℕ に関する足し算、掛け算、順序
---

このセクションでは、$(\mathbb{N}, 0, s)$ はペアノ システムであり、その算術演算を定義します。各演算は再帰定理に由来し、各ルールは帰納法による証明に由来します。証明は短いですが、注意深く読んでください。それぞれにおいて、帰納法は 1 つの変数に対して実行され、他の変数は固定されたままになります。

## 追加

$m \in \mathbb{N}$を修正。 $X = \mathbb{N}$、$a = m$、$g = s$ を使用した再帰定理 (@thm:recursion-theorem) は、次のような 1 つの関数 $n \mapsto m + n$ を与えます。
$$ m + 0 = m, \qquad m + s(n) = s(m + n) \quad \text{for each } n \in \mathbb{N} . $$ {#eq:nq-add}
これを各 $m$ に対して行うと、任意の 2 つの自然数の合計 $m + n$ が定義されます。 2 番目のルールは、もう 1 つのステップを追加するには、既存のステップを追加してから、さらに 1 つのステップを実行することを意味します。以下は、$3 + 2$ と $2 = s(1)$ および $1 = s(0)$ です。
$$ 3 + 2 = s(3 + 1) = s(s(3 + 0)) = s(s(3)) = s(4) = 5 . $$
@fig:addition-recursion は、この方法で入力された合計の表を 1 列ずつ表示します。

::: figure fig:addition-recursion {fig=f1-addition-recursion width=0.55}
$m, n$ の $m + n$ の 0 ～ 4 の合計。網掛けの列は $m + 0 = m$ です。各矢印は、ルール $m + s(n) = s(m + n)$ の 1 つの使用法です。次のセルは、その前のセルの後続セルです。色付きのセルは $3 + 2$ の計算です。
:::

$n = 0$ の場合、2 番目のルールは $m + 1 = m + s(0) = s(m + 0) = s(m)$ を与えます。したがって、第 7 章にあるように、$m$ の後継は $m + 1$ です。 @eq:nq-add のルールでは、右側のステップで $m + 0$ と $m + s(n)$ について説明します。次の補題はゼロとステップを左に移動します。

::: lemma lem:nq-add-left (左がゼロと後継者)
すべての $m, n \in \mathbb{N}$:

1. $0 + n = n$;
2. $s(m) + n = s(m + n)$。
:::

::: proof
1. $n$ の誘導により。 $n = 0$ の場合: $0 + 0 = 0$ by @eq:nq-add。 $0 + k = k$の場合は$0 + s(k) = s(0 + k) = s(k)$。

2. $m$ を修正し、$n$ で誘導を使用します。 $n = 0$の場合: $s(m) + 0 = s(m) = s(m + 0)$。 $s(m) + k = s(m + k)$の場合、
$$ s(m) + s(k) = s(s(m) + k) = s(s(m + k)) = s(m + s(k)) , $$
ここで、最初と最後のステップでは @eq:nq-add を使用し、中間のステップでは帰納法仮説を使用します。
:::

::: lean lem:nq-add-left
:::

::: proposition prop:nat-add-comm (加算は可換です)
すべての$m, n \in \mathbb{N}$、$m + n = n + m$。
:::

::: proof
$m$ を修正し、$n$ で誘導を使用します。 $n = 0$ の場合: @eq:nq-add による $m + 0 = m = 0 + m$、および @lem:nq-add-left のパート 1。 $m + k = k + m$ と仮定します。それから
$$ m + s(k) = s(m + k) = s(k + m) = s(k) + m , $$
@eq:nq-add、帰納仮説、および @lem:nq-add-left のパート 2 による。
:::

加算も結合します: $(k + m) + n = k + (m + n)$。証明は $n$ の短い帰納法であり、それは @exr:nq-add-assoc です。今後、結合性と可換性を自由に使用し、合計では括弧を削除します。

::: proposition prop:nq-add-cancel (キャンセル)
すべての $k, m, n \in \mathbb{N}$:

1. $k + m = k + n$の場合は$m = n$。
2. $m + n = 0$ の場合は、$m = 0$ と $n = 0$。
:::

::: proof
1. $k$ の誘導により。 $k = 0$ の場合、クレームは @lem:nq-add-left のパート 1 による $m = n$ です。 $k$ のクレームを想定し、$s(k) + m = s(k) + n$ とします。 @lem:nq-add-left、$s(k + m) = s(k + n)$ による。 $s$ は単射なので $k + m = k + n$、帰納仮説により $m = n$ が得られます。

2. $n \neq 0$ と仮定します。 0 は後継ではないため、@lem:nq-zero-or-successor、一部の $j$ については $n = s(j)$、次に $m + n = s(m + j) \neq 0$ になります。つまり、$n = 0$、そして $m = m + 0 = 0$ です。
:::

キャンセルは、第 6 章で @def:int-pair の関係が推移的であることを証明するために使用されたという事実です。これで公理から証明されました。

## 掛け算

$m$を修正。 $X = \mathbb{N}$、$a = 0$、$g(x) = x + m$ の再帰定理により、次の 1 つの関数 $n \mapsto m \cdot n$ が得られます。
$$ m \cdot 0 = 0, \qquad m \cdot s(n) = m \cdot n + m . $$ {#eq:nq-mul}
したがって、乗算は加算を繰り返します: $2 \cdot 3 = 2 \cdot 2 + 2 = (2 \cdot 1 + 2) + 2 = ((2 \cdot 0 + 2) + 2) + 2 = 6$。 $m \cdot n$ を $mn$ と書きますが、いつものように、乗算は加算よりも強く結合します。

::: proposition prop:nq-mul-rules (掛け算のルール)
すべての $k, m, n \in \mathbb{N}$:

1. $0 \cdot n = 0$、$\; s(m) \cdot n = mn + n$、および $1 \cdot n = n$。
2. $k(m + n) = km + kn$;
3. $mn = nm$;
4. $(km)n = k(mn)$;
5. $mn = 0$ の場合は、$m = 0$ または $n = 0$。
:::

::: proof
パート 2 とパート 5 を証明します。パート 1 は、@lem:nq-add-left の証明と同様に、$n$ に関する帰納法です。その3は@exr:nq-mul-commです。パート 4 は、パート 2 を使用した $n$ の導入です。

2. $k$ と $m$ を修正し、$n$ で誘導を使用します。 $n = 0$の場合: $k(m + 0) = km = km + 0 = km + k \cdot 0$。 $k(m + j) = km + kj$ と仮定します。それから
$$ k(m + s(j)) = k \cdot s(m + j) = k(m + j) + k = km + kj + k = km + k \cdot s(j) . $$
この手順では、@eq:nq-add、@eq:nq-mul、帰納仮説、および再び @eq:nq-mul を使用します。

5. $m \neq 0$ と $n \neq 0$ があるとします。一部の $a, b$ については、@lem:nq-zero-or-successor、$m = s(a)$、および $n = s(b)$ による。それから
$$ mn = m \cdot s(b) = mb + m = mb + s(a) = s(mb + a) \neq 0 . $$
:::

## 注文

::: definition def:nq-nat-order (ℕの注文)
$m, n \in \mathbb{N}$ の場合、$m \leq n$ は、一部の $k \in \mathbb{N}$ については $n = m + k$ を意味します。 $m \leq n$、$m \neq n$の場合は$m < n$と書きます。
:::

これが第 7 章で言葉で与えられた定義です。ここで、それが期待どおりの特性を備えていることを証明します。

::: proposition prop:nq-nat-order (ℕは完全に注文されています)
関係 $\leq$ は、$\mathbb{N}$ (@def:total-order) の合計注文です。すべての $k, m, n \in \mathbb{N}$:

1. $s(m) \leq n$ の場合に限り、$m < n$。
2. $m \leq n$ の場合は、$m + k \leq n + k$ と $mk \leq nk$。
:::

::: proof
反射的: $m = m + 0$。推移: $n = m + k$ および $p = n + l$ の場合は、$p = m + (k + l)$。非対称: $n = m + k$ と $m = n + l$ の場合は、$m + 0 = m + (k + l)$。 $k + l = 0$のキャンセルにより、@prop:nq-add-cancelによる$k = l = 0$、そして$m = n$。

合計: $m$ を修正し、$n$ の帰納法によって $m \leq n$ または $n \leq m$ であることを証明します。 $n = 0$ の場合: $m = 0 + m$、つまり $0 \leq m$。 $m \leq n$ または $n \leq m$ と仮定します。 3つのケースがあります。

- $m \leq n$ の場合は、$n = m + k$、次に $s(n) = m + s(k)$、つまり $m \leq s(n)$ とします。
- $n = m$なら$s(n) = m + 1$、つまり$m \leq s(n)$。
- $n < m$ の場合は、$m = n + k$ と $k \neq 0$。つまり、一部の $j$ では $k = s(j)$、@lem:nq-add-left では $m = n + s(j) = s(n) + j$ になります。つまり$s(n) \leq m$。

1. $m < n$ の場合、3 番目のケースのように、$n = m + k$ と $k \neq 0$、つまり $k = s(j)$ と $n = s(m) + j$ になります。逆に、$n = s(m) + j$であれば$n = m + s(j)$、つまり$m \leq n$となります。そして、$m + s(j) = m + 0$はキャンセルにより$s(j) = 0$となるため、$n \neq m$。

2. $n = m + j$ の場合は、@prop:nq-mul-rules のパート 2 による $n + k = (m + k) + j$ および $nk = mk + jk$。
:::

パート 1 では、厳密には $m$ と $s(m)$ の間に自然数は存在しないと述べています。 @sec:rationals では、逆の順序が成立します。つまり、任意の 2 つの数値の間に 3 番目の数値が存在します。

::: check chk:nq-arith
1. $1 = s(0)$、$2 = s(1)$、$3 = s(2)$、$4 = s(3)$ のみを使用して、@eq:nq-mul と @eq:nq-add から $2 \cdot 2$ を段階的に計算します。
2. @prop:nat-add-comm の証明は @lem:nq-add-left のパート 2 をどこで使用しますか?
3. すべての $m, n$ について $m \leq m + n$ を証明し、各 $n$ について $0 \leq n$ を証明します。
:::
