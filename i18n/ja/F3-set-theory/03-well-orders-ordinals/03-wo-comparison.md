---
title: 正常な順序の比較
---

2 つの有限セットはサイズによって比較できます。要素を 1 つずつ照合し、どちらのセットが最初になくなるかを確認します。 2 つの順序が正しい場合は、カウントせずに同じ考え方が機能します。一方の最小要素をもう一方の最小要素と照合し、次に次の要素を次の要素と照合し、続けます。 $\mathbb{N} \cup \{\infty\}$ の $\infty$ など、直前の先行がないポイントでは、まだ使用されていない他の順序の最小要素と一致します。このセクションの定理は、プロセスが明確に定義されており、3 つの方法のいずれかで終了することを示しています。

## 比較定理

::: theorem thm:wo-comparison (正常な順序の比較)
$A$ と $B$ を順序の整ったセットとする。したがって、これらのうちの 1 つが正確に当てはまります。

1. $A \cong B$;
2. 一部の $b \in B$ の場合は $A \cong B_b$。
3. 一部の $a \in A$ の場合は $A_a \cong B$。

各ケースで同型は一意であり、ケース 2 または 3 では点 $b$ または $a$ は一意です。
:::

証明は段階的にマッチングを構築するものではありません。マッチング全体をペアのセットとして一度に書き留めます。 $A$の$a$より下の部分が$B$の$b$より下の部分と同じ形状である場合、点$a$は点$b$になります。次に、このペアのセットが初期セグメント間の同型であること、および 2 つのセグメントの 1 つが全体の次数であることを確認します。

::: proof
しましょう
$$ f = \{(a, b) \in A \times B : A_a \cong B_b\} . $$ {#eq:wo-matching}
*ステップ 1: $f$ は単射関数です。* $(a, b)$ と $(a, b')$ が $f$ にある場合、$B_b \cong A_a \cong B_{b'}$、つまり @prop:wo-segments-distinct の $b = b'$ になります。同様に、$f$ の $(a, b)$ と $(a', b)$ は $a = a'$ になります。 $D \subseteq A$ を $f$ のドメインとし、$R \subseteq B$ をその範囲とします。

*ステップ 2: $f$ は増加します。* $(a, b) \in f$ と $a' < a$ とします。 $g : A_a \to B_b$を同型写像とする。 $A_a$ のセグメント $A_{a'}$ を、$g(a')$ の下の $B_b$ のセグメント、つまり $A_{a'} \cong B_{g(a')}$ にマッピングします。つまり、$a' \in D$と$f(a') = g(a') < b = f(a)$です。これは 2 つのことを示しています。$D$ は $A$ の初期セグメントであり、$f$ は増加しています。 $A$ と $B$ の役割を交換した同じ議論は、$R$ が $B$ の初期セグメントであることを示します。したがって、$f$ は、$D$ の $R$ への同型写像です。

*ステップ 3: $D = A$ または $R = B$。* そうでないとします。次に、@prop:wo-segments-are-wa による、一部の $a$ および $b$ の $D = A_a$ および $R = B_b$。ここで、$f$ は、$A_a$ の $B_b$ への同型写像であるため、$(a, b) \in f$、および $a \in D = A_a$ になります。これは誤りです。

*ステップ 4: 3 つのケース。* $D = A$ と $R = B$ の場合は、$A \cong B$。 $D = A$ と $R \ne B$ の場合は、$b$ の場合は $R = B_b$、$A \cong B_b$ になります。 $D \ne A$の場合は$R = B$、$A_a \cong B$となります。

*ステップ 5: 1 つのケースのみが当てはまります。* $A \cong B$ と $A \cong B_b$ の場合、次に $B \cong B_b$、対 @prop:wo-no-segment-iso。 $A_a \cong B$と$A \cong B_b$の場合、$g : A \to B_b$を同型とする。これは、$A_a$ を $B_b$ のセグメントである $B_{g(a)}$ にマッピングするため、再び @prop:wo-no-segment-iso に対して $B \cong A_a \cong B_{g(a)}$ をマッピングします。 $A \cong B$ と $A_a \cong B$ のケースは、役割が交換された最初のケ​​ースです。同型写像の一意性は @prop:wo-iso-unique であり、$a$ または $b$ の一意性は @prop:wo-segments-distinct です。
:::

::: lean thm:wo-comparison
:::

@eq:wo-matchingの集合$f$は、$A \times B$の部分集合として、分離による集合(@def:zfc-separation)となる。証明では何も選択しません。各ペアが $f$ にあるかどうかは、どの選択にも依存しない特性によって異なります。第 4 章では、超有限再帰によってこの種のマップを構築します。上記の証明は、その方法の初期のケースです。

@fig:wo-comparison はケース 2 を示します。マッチングでは、各自然数をそれ自体に取り込み、$A$ の $\mathbb{N}$ のコピー後の最初の点を $B$ のその後の最初の点に、2 番目の点を 2 番目に取り込みます。その後、$A$ が実行され、$B$ が実行されます。

::: figure fig:wo-comparison {fig=f3-wo-comparison width=0.85}
下から順当な２頭が合わせた。オーダー $A$ は、$\mathbb{N}$ のコピーにさらに 2 ポイントを加えたもので、$B$ は、$\mathbb{N}$ のコピーにさらに 5 ポイントを加えたものです。マッチングにより、$A$ の各ポイントがその下の $B$ のポイントに結合されます。最後に結合された点の後の $B$ の点は色で表示されます。$A$ は、$B$ の 3 番目の追加点の下にある $B$ のセグメントと同形です。
:::

## 順調な注文での事前注文

$A$ が $B$ または初期セグメント $B_b$ と同型の場合は、$A \preceq B$ と書き込みます。比較定理によれば、任意の 2 つの整数は $A \preceq B$ または $B \preceq A$ になります。また、$A \preceq B$ と $B \preceq A$ を合わせると $A \cong B$ になるとも述べています。そうでない場合は、3 つのケースのうち 2 つが同時に成立します。したがって、同型写像に至るまでの整次数は線形順序を形成します。次のセクションでは、この順序のクラスをセット、つまり順序数にします。

::: pitfall
命令 $\preceq$ は、サブセットではなく、初期セグメントへの同型写像を要求します。次数 $\mathbb{N}$ は、初期セグメントである $\{0, 1\} \times \mathbb{N}$ のサブセット $\{0\} \times \mathbb{N}$ と同型です。また、サブセット $\{1\} \times \mathbb{N}$ とも同型ですが、そうではありません。整次の場合、2 つの概念は最終的に一致します。$A$ が $B$ のサブセットと同型の場合、$A \preceq B$ (@exr:wo-order-preserving-type) になります。
:::

## 有限の整次数の比較

有限の適切な順序の場合、@eq:wo-matching のマッチングは、並行して読み取られる @alg:wo-check のリストになります。 $A$ の $k$ 番目の要素はその下に $k$ 要素があるため、そのセグメントは $B$ の $k$ 番目の要素のセグメントと同型です。

::: algorithm alg:wo-compare (2 つの有限の井戸次数を比較する)
1. $A$ および $B$ を @alg:wo-check の昇順で $a_0 < a_1 < \dots < a_{m-1}$ および $b_0 < b_1 < \dots < b_{n-1}$ としてリストします。
2. $i = 0, 1, \dots, \min(m, n) - 1$用
3. | $f(a_i) = b_i$を設定
4. $m = n$の場合: $f$と「$A \cong B$」を返します
5. $m < n$の場合: $f$と「$A \cong B_{b_m}$」を返します
6. $f$ と "$A_{a_n} \cong B$" を返します。$f$ は、$A_{a_n}$ の $B$ への同型写像です。
:::

パッケージ `examples/F3/wellorder` の Go 関数 `Compare` も同じことを行います。一致をマップとして返し、大文字と小文字を $0$、$-1$、または $+1$ として返します。

```go file=examples/F3/wellorder/wellorder.go region=compare
f := map[int]int{}
i := 0
for i < len(la) && i < len(lb) {
    f[la[i]] = lb[i] // the least element not yet matched goes to the least element not yet used
    i++
}
switch {
case i == len(la) && i == len(lb):
    return f, 0, true
case i == len(la):
    return f, -1, true // a runs out first: f maps a onto the segment of b below lb[i]
default:
    return f, +1, true // b runs out first
}
```

パッケージのテストでは、有限のウェルオーダーのランダムなペアを構築し、ケースがサイズ ($m = n$ の場合は $0$、$m < n$ の場合は $-1$、$m > n$ の場合は $+1$) と一致することを確認します。有限次数の場合、比較定理はこれ以上のことを示しません。その内容は、@ex:wo-isomorphisms が示すように、サイズが問題を決定しない無限の場合にあります。

::: check chk:wo-comparison
1. @thm:wo-comparison のどちらの場合が $A = \mathbb{N} \cup \{\infty\}$ と $B = \{0, 1\} \times \mathbb{N}$ に当てはまりますか?ポイント $b$ または $a$ を与えます。
2. 証明では、なぜ $f$ のドメイン $D$ が $A$ の最初のセグメントなのでしょうか?
3. $A$: $2 < 0 < 1$ および $B$: $1 < 3 < 0 < 2$ で @alg:wo-compare を実行します。
:::
