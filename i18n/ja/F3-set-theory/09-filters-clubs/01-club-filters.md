---
title: フィルターと理想をセットで
---

分析における多くのステートメントは、「ほぼすべての」点に何かが当てはまると述べています。有限数を除くすべてのインデックスでその項が $L$ に近い場合、シーケンスは $L$ に収束します。フィルターは「ほぼすべて」を正確にします。これは、大きなセットとしてカウントされるセットのファミリーです。このセクション全体を通じて、$S$ は空ではないセットです。

::: definition def:club-filter (フィルター)
$S$ の **フィルター** は、これら 4 つのプロパティを持つ $F \subseteq \mathcal{P}(S)$ ファミリです。

1. $S \in F$。
2. $\emptyset \notin F$。
3. $A \in F$ と $A \subseteq B \subseteq S$ の場合は、$B \in F$。
4. $A \in F$ と $B \in F$ の場合は、$A \cap B \in F$。
:::

::: lean def:club-filter
:::

$A \in F$ を「$A$ が大きい」と読みます。この場合、集合全体は大きく、空集合は大きくなく、大きな集合のスーパーセットは大きく、2 つの大きな集合は大きな集合内で結合します。帰納法により、$F$ の有限多数のメンバーの共通部分は $F$ にあるため、空ではありません。一部の書籍ではプロパティ 2 が削除され、プロパティ 2 を持つフィルタが *proper* と呼ばれます。セクション 9.8 に示すように、Mathlib も同様です。

::: definition def:club-principal (主要フィルター)
$A$ を $S$ の空でないサブセットとします。 $A$ の **主フィルタ** は $\langle A \rangle = \{B \subseteq S : A \subseteq B\}$ ファミリです。一部の $A$ に対してフィルターが $\langle A \rangle$ である場合、フィルターは *プリンシパル* であり、そうでない場合は *非プリンシパル* です。
:::

::: lean def:club-principal
:::

ファミリ $\langle A \rangle$ には 4 つのプロパティがあります。 $S$が含まれています。 $A \ne \emptyset$ 以降、$\emptyset$ は含まれません。 $A$ のスーパーセットのスーパーセットには $A$ が含まれ、$B \supseteq A$ と $C \supseteq A$ の場合は $B \cap C \supseteq A$ が含まれます。 $S$ の最小フィルターは $\langle S \rangle = \{S\}$ です。 $A \subseteq B$ の場合、$\langle B \rangle \subseteq \langle A \rangle$: セットが小さいほど、フィルターが大きくなります。

有限集合では、各フィルターが主になります。 $F$ を有限集合 $S$ のフィルターとし、$A$ を $F$ のすべてのメンバーの共通部分とします。メンバーの数は有限であるため、プロパティ 4 による $A \in F$ と $A$ は空ではありません。 $F$ の各メンバーには $A$ が含まれており、$A$ の各スーパーセットはプロパティ 3 によって $F$ に含まれます。つまり、$F = \langle A \rangle$ になります。したがって、$n$ ポイントを含むセットには、空ではないサブセットごとに 1 つずつ、正確に $2^n - 1$ フィルターが含まれます。 @fig:club-filter-lattice は、3 点のセットに 7 つのフィルターを示します。

::: figure fig:club-filter-lattice {fig=f3-club-filter-lattice width=0.7}
$S = \{a, b, c\}$ のフィルター。それぞれは、空ではない $A \subseteq S$ の主フィルター $\langle A \rangle$ です。フィルターから大きなフィルターへと線が伸びています。最小のフィルターは $\langle S \rangle = \{S\}$ です。上部の 3 つのカラーフィルターは、セクション 9.2 の限外フィルターです。
:::

無限集合には主ではないフィルターがあります。

::: definition def:club-frechet (フレシェフィルター)
$S$ を無限集合とする。 $S$ の **フレシェ フィルター**は、$S$ の有限サブセットのファミリーです。つまり、$S \setminus A$ が有限になるようなセット $A \subseteq S$ です。
:::

::: lean def:club-frechet
:::

フレシェフィルターはフィルターです。集合 $S \setminus S = \emptyset$ は有限ですが、$S \setminus \emptyset = S$ は有限ではありません。 $A \subseteq B$の場合は$S \setminus B \subseteq S \setminus A$。そして、$S \setminus (A \cap B) = (S \setminus A) \cup (S \setminus B)$ は 2 つの有限集合の和集合です。 Fréchet フィルタは非プリンシパルです。それが$\langle A \rangle$であるとします。各 $x \in S$ の集合 $S \setminus \{x\}$ は有限であるため、$A \subseteq S \setminus \{x\}$ となります。そうすると、$A$には要素がありませんが、これは不可能です。

$\omega$ では、Fréchet フィルターにより F1 と分析の制限が与えられます。実数のシーケンス $(x_n)$ は、各 $\varepsilon > 0$ に対して集合 $\{n : |x_n - L| < \varepsilon\}$ がフレシェ フィルター内にある場合に限り、$L$ に収束します。これは、「限られた多くの $n$ を除くすべての人にとって」という新しい形式のフレーズです。

*ファミリーからのフィルター。* $S$ のサブセットのファミリー $\mathcal{B}$ は、$\mathcal{B}$ の有限多数のメンバーと $k \ge 1$ の各交差 $B_1 \cap \dots \cap B_k$ が空でない場合、*有限交差プロパティ* を持ちます。次に、そのような交差を含むセット $C \subseteq S$ と $S$ がフィルターを形成します。これは、$\mathcal{B}$ によって生成された *フィルターです。 $\mathcal{B}$ を含む各フィルターには、プロパティ 3 および 4 によってそれが含まれます。たとえば、$\{a, b, c\}$ 上のファミリー $\{\{a, b\}, \{b, c\}\}$ は $\langle \{b\} \rangle$ を生成します。不可算セット $S$ では、セット $S \setminus \{x\}$ のファミリーがフレシェ フィルターを生成します。可算補数をもつセットは、2 つの可算セットの和集合が可算であるため、より大きなフィルターを形成します。

フィルターは大きなセットを収集します。理想は小さなセットを集めます。

::: definition def:club-ideal (理想的な)
$S$ の **理想的な** は、$\emptyset \in I$ と $S \notin I$ のようなファミリー $I \subseteq \mathcal{P}(S)$ で、$I$ のメンバーの各サブセットは $I$ にあり、$I$ の 2 つのメンバーの結合は $I$ にあります。
:::

::: lean def:club-ideal
:::

この 2 つの概念は二重です。 $F$ が $S$ のフィルターである場合、$\{S \setminus A : A \in F\}$ は理想値、つまり $F$ の *二重理想値* になります。理想の 4 つの特性は、ド モルガンの法則によるフィルターの特性から得られます。同じマップが理想をフィルター、つまり *デュアル フィルター* に変換します。無限セットの有限サブセットは、フレシェ フィルターに対する理想的な双対を形成します。 $\langle A \rangle$ の二重理想は、$S \setminus A$ のサブセットのファミリーです。

*有限集合上のすべてのフィルター。* コンピューターは、すべてのファミリーを検索することによって、小さな集合上のフィルターを見つけることができます。 $S = \{0, 1, \dots, n - 1\}$ のサブセットを $2^n$ の下の数字としてコード化します。$A$ のコードには、$x \in A$ のときにビット $x$ が設定されます。次に、$A \subseteq B$ はテスト `a&b == a` であり、$A \cap B$ のコードは `a&b` です。

::: algorithm alg:club-filters (有限セットのフィルター)
1. 入力: 数値 $n \le 4$
2. $S = \{0, \dots, n - 1\}$ のサブセットの各ファミリー $F$ について:
3. | $S \in F$ および $\emptyset \notin F$ の場合:
4. | |すべての $A \in F$ および $B \subseteq S$ について、$A \subseteq B$ は $B \in F$ を意味し、$B \in F$ は $A \cap B \in F$ を意味する場合:
5. | | |出力$F$
:::

パッケージ `examples/F3/filter` は、コード $a$ のサブセットがメンバーである場合、そのビット $a$ が設定される 64 ビット ワードとしてファミリーをコード化します。 3行目と4行目はテストです

```go file=examples/F3/filter/filter.go region=filter
full := uint(1)<<n - 1 // the code of the whole set S
if !f.Has(full) || f.Has(0) {
    return false
}
for a := uint(0); a <= full; a++ {
    if !f.Has(a) {
        continue
    }
    for b := uint(0); b <= full; b++ {
        if a&b == a && !f.Has(b) { // a is a subset of b
            return false
        }
        if f.Has(b) && !f.Has(a&b) { // the intersection is missing
            return false
        }
    }
}
return true
```

そして、検索はすべての $2^{2^n}$ ファミリに対して実行されます。

```go file=examples/F3/filter/filter.go region=filters
var out []Family
m := uint(1) << n // the number of subsets of S
for f := uint64(0); f < uint64(1)<<m; f++ {
    if IsFilter(n, Family(f)) {
        out = append(out, Family(f))
    }
}
return out
```

$n = 0, 1, 2, 3, 4$ の場合、$0, 1, 3, 7$ フィルターと $15$ フィルター ($2^n - 1$) が検索されます。上記の議論が証明しているように、テストでは、それぞれがそのメンバーの共通部分の主要なフィルターであることを確認します。 $n = 4$ の場合、検索では $65536$ ファミリがテストされます。 $n = 5$ の場合、約 $4.3 \times 10^9$ ファミリがあり、上記の議論はどの検索よりも高速です。

::: check chk:club-filters
1. $\omega$ のサブセットの次のファミリーのうちどれがフィルターですか? (a) $0$ と $1$ を含むセット。 (b) 無限集合。 (c) 各偶数を含むセット。 (d) 有限個を除くすべての偶数を含む集合。
2. $\{\{a, b\}, \{b, c\}\}$ によって生成された $\{a, b, c\}$ のフィルターをセットのリストとして書き留めます。
3. $\omega_1$ の可算部分集合のイデアルの二重フィルターは何ですか?
:::
