---
title: 組合と製品
---

当初の 2 つのホテルがそれぞれ満室で、どちらも冬の間休業するとします。 1 つのホテルに両方の宿泊客全員を宿泊できるでしょうか?はい: 最初のホテルのゲストを偶数の部屋に配置し、2 番目のホテルのゲストを奇数の部屋に配置します。自然数ごとに 1 つずつ、無限に多くの満室のホテルはどうなるでしょうか?このセクションでは、答えが再び「はい」であり、証明には選択した公理の小さな部分が必要であることを示します。

## 積と有限和集合

::: proposition prop:card-product-countable (可算集合の積)
$A$ と $B$ が可算であれば、$A \times B$ も可算です。
:::

::: proof
@prop:countable-iff-injection による単射関数 $f \colon A \to \mathbb{N}$ と $g \colon B \to \mathbb{N}$ を考えます。 @prop:card-pairing のペア $\pi$ を使用して、$h(a, b) = \pi(f(a), g(b))$ によって $h \colon A \times B \to \mathbb{N}$ を定義します。 $h(a, b) = h(a', b')$ の場合、$\pi$ は単射なので $(f(a), g(b)) = (f(a'), g(b'))$、つまり $f(a) = f(a')$ と $g(b) = g(b')$、したがって $a = a'$ と $b = b'$ になります。したがって、$h$ は単射的であり、$A \times B$ は可算です。
:::

::: lean prop:card-product-countable
:::

$k$ の帰納により、可算集合の積 $A_1 \times \dots \times A_k$ が可算になります。たとえば、整数座標を持つ空間の点のセットである $\mathbb{Z}^3$ は可算であり、各 $k$ の $\mathbb{Q}^k$ も同様です。

::: proposition prop:card-union-two (2 つの可算集合の和集合)
$A$ と $B$ が可算であれば、$A \cup B$ も可算です。
:::

::: proof
単射関数 $f \colon A \to \mathbb{N}$ と $g \colon B \to \mathbb{N}$ を考えます。 $h \colon A \cup B \to \mathbb{N}$ を次のように定義します
$$ h(x) = \begin{cases} 2 f(x) & \text{if } x \in A, \\ 2 g(x) + 1 & \text{if } x \in B \setminus A. \end{cases} $$
$A \cup B$ の各要素は、2 つのケースが重複しないため、正確に 1 つの値を取得します。 $h(x) = h(y)$にしましょう。値が偶数の場合は、$x, y \in A$ と $2f(x) = 2f(y)$、つまり $x = y$ になります。奇数なら$x, y \in B$と$2g(x) + 1 = 2g(y) + 1$なので$x = y$。したがって、$h$ は単射法です。
:::

その証拠が両ホテルの冬季プランだ。帰納法により、有限個の可算集合の和集合は可算になります。

## 可算結合

::: proposition prop:card-countable-union (可算集合の可算和集合)
$(A_k)_{k \in \mathbb{N}}$ を可算集合の族とする。この場合、和集合 $\bigcup_{k \in \mathbb{N}} A_k$ は可算です。
:::

::: proof
$U = \bigcup_{k} A_k$ と $K = \{k \in \mathbb{N} \mid A_k \neq \varnothing\}$ とします。 $K$ が空の場合、$U$ は空で可算です。それ以外の場合は、$k \in K$ ごとに全射関数 $g_k \colon \mathbb{N} \to A_k$ を選択します。 1 つは @prop:countable-iff-injection によって存在します。 $G(k, n) = g_k(n)$ で $G \colon K \times \mathbb{N} \to U$ を定義します。各 $x \in U$ は $A_k$ に含まれるため、$k \in K$、および $n$ の $x = g_k(n)$ になります。したがって、$G$ は全射です。セット $K \times \mathbb{N}$ は $\mathbb{N} \times \mathbb{N}$ のサブセットであるため、@prop:card-pairing および @cor:card-subset-countable で数えることができます。したがって、$U$ は @cor:card-image-countable によって数えられます。
:::

ホテルの場合: ホテル $k$ のゲスト $n$ が、部屋 $\pi(k, n)$ に行きます。各部屋の宿泊客は最大でも 1 名で、ホテルによっては宿泊客が数名しかいない場合、部屋が空のままになることもあります。

::: remark rem:card-countable-choice (選択公理が入る場所)
証明では、$k$ ごとに 1 つの全射 $g_k$ を選択するため、無限に多くの選択が行われ、どの全射を採用するかを指示するルールはありません。各セット $A_k$ には多くのリストがあり、仮説の中のどれも 1 つを選択しません。このような一連の選択が可能であるという原理は、可算選択の公理です。これは第 5 章の選択公理の弱い形式です。1963 年にソロモン フェフェルマンとアズリエル レヴィは、選択形式がなければ通常の集合の公理では命題を証明できないことを示しました。 $\mathbb{R}$ が可算集合の可算和集合であることも除外できません。実際には、通常、セットにはリストが付属しており、選択する必要はありません。例えば$\mathbb{Q} = \bigcup_{b \geq 1} \{\frac ab \mid a \in \mathbb{Z}\}$、各ピースのリスト$a \mapsto \frac{z(a)}{b}$は数式で与えられます。数学者とLeanの Mathlib は選択公理を受け入れており、この本も同様です。証明でそれが使用される場合、私たちはそう言います。
:::

## 有限リスト

::: proposition prop:card-finite-sequences (自然数の有限リスト)
$L$ を、任意の長さ $k \geq 0$ の自然数のすべての有限リスト $(a_1, \dots, a_k)$ の集合とする。すると、$L$ は可算無限になります。
:::

::: proof
$p_1 = 2$、$p_2 = 3$、$p_3 = 5, \dots$ を昇順の素数とします。リスト $(a_1, \dots, a_k)$ を次の宛先に送信します。
$$ c(a_1, \dots, a_k) = p_1^{a_1 + 1} \, p_2^{a_2 + 1} \cdots p_k^{a_k + 1} , $$
そして空のリストを$c() = 1$に。 2 つのリストに同じ値 $N$ があるとします。算術の基本定理 (@thm:fundamental-theorem-arithmetic) により、$N$ は素因数分解を 1 つだけ行います。リストの長さは、各指数 $a_i + 1$ が少なくとも 1 であるため、$N$ を分割する素数の数 ($p_1, \dots, p_k$) です。エントリ $a_i$ は、$p_i$ の指数より 1 小さいです。したがって、2 つのリストは等しく、$c$ は単射的です。したがって、長さ 1 のリスト $(n)$ がすでに $\mathbb{N}$ のコピーを形成しているため、$L$ は可算であり、無限です。
:::

たとえば、$c(2, 0, 1) = 2^3 \cdot 3^1 \cdot 5^2 = 600$ の場合、番号 $90 = 2 \cdot 3^2 \cdot 5$ は $c(0, 1, 0)$ になります。数値 $10 = 2 \cdot 5$ は、3 で割らないため、$c$ の値ではありません。これは許容されます。$c$ は、全射ではなく単射です。指数は $a_i$ ではなく $a_i + 1$ であるため、ゼロのエントリは因数分解で素数を残し、リスト $(1)$ と $(1, 0)$ は異なる数値 $4$ と $12$ を取得します。

この提案は多くの結果をもたらします。それぞれの有限テキストは文字の有限リストであり、有限のアルファベットの文字には番号を付けることができます。したがって、任意の有限アルファベットのすべての有限テキストのセットは可算です。これには、誰もが作成できるすべての書籍、すべての証明、およびすべてのコンピューター プログラムが含まれます。

::: example ex:card-polynomials (整数係数を持つ多項式)
整数係数を持つ多項式 $c_0 + c_1 x + \dots + c_k x^k$ は、その係数のリスト $(c_0, \dots, c_k)$ によって与えられます。 @ex:card-integers の全単射 $z \colon \mathbb{N} \to \mathbb{Z}$ を使用すると、これらのリストは自然数のリストに対応します。したがって、整数係数を持つ多項式の集合 $\mathbb{Z}[x]$ は可算です。 @exr:card-algebraic-countable は、これを使用して、そのような多項式の根である数値が可算集合を形成することを示します。
:::

::: pitfall pit:card-infinite-product
このセクションの積には、有限の多くの要素があります。すべての自然数の無限シーケンスの集合である無限積 $\mathbb{N} \times \mathbb{N} \times \cdots$ は数えられません。また、0 と 1 の無限シーケンスの集合もカウントできません。次のセクションでこれを証明します。有限リストは可算です。無限シーケンスはそうではありません。
:::

::: pitfall pit:card-union-uncountable-index
@prop:card-countable-union is about a family indexed by $\mathbb{N}$.それぞれ 1 つの要素を持つ無数のセットの和集合は、$\mathbb{R} = \bigcup_{x \in \mathbb{R}} \{x\}$ のように無数になる可能性があります。
:::

::: check chk:card-unions
1. 数え切れないほどのホテルがある冬季プランのホテル 3 の宿泊者 2 の部屋を計算します。
2. Find the list $(a_1, \dots, a_k)$ with $c(a_1, \dots, a_k) = 2^2 \cdot 3^4 \cdot 5 = 1620$.
3. 有理座標を持つ平面の点の集合はなぜ可算であるのでしょうか?
:::
