---
title: ウルトラフィルター
---

フィルターは、一部のセットが大きいことを示しています。各セットについて決める必要はありません。 $\omega$ の Fréchet フィルターには偶数も奇数も含まれていません。限外濾過器は各セットについて決定します。

::: definition def:club-ultrafilter (ウルトラフィルター)
$S$ の **ultrafilter** は、$A \subseteq S$ ごとに $A \in U$ または $S \setminus A \in U$ となる、$S$ 上のフィルター $U$ です。
:::

::: lean def:club-ultrafilter
:::

両方ではありません: $A \cap (S \setminus A) = \emptyset$、およびフィルターに $\emptyset$ が含まれていません。したがって、限外フィルターは $S$ のサブセットを大きいものと小さいものに分割し、大きいセットの補数は小さくなります。各ポイント $a \in S$ の主フィルター $\langle \{a\} \rangle$ は限外フィルターです。 $a \in A$ の場合は $A$、$a \notin A$ の場合は $S \setminus A$ が含まれます。私たちはこれを $a$ の *主要限外濾過装置* と呼んでいます。 @fig:club-ultrafilter-choice は、限外フィルターの選択を示します。

::: figure fig:club-ultrafilter-choice {fig=f3-club-ultrafilter-choice width=0.75}
セット $S$ はサブセット $A$ とその補集合 $S \setminus A$ に分割されます。限外フィルター $U$ には、2 つの部分のうちの 1 つ (ここでは $A$) がカラーで含まれています。 $A$ を再度切り取ると、$U$ には 2 つの新しい部分のうちの 1 つが正確​​に含まれます。
:::

F2、第 2 章では、ブール代数 (@def:bool-filter、@def:bool-ultrafilter) のフィルターとウルトラフィルターを定義します。 $S$ のサブセットはブール代数を形成し、その上で 2 つの定義は私たちの定義と一致します。次の命題は、定義の他の 2 つの形式を示します。

::: proposition prop:club-ultrafilter-char (限外フィルターの 3 つの形式)
$U$ を $S$ のフィルターとします。これらのステートメントは同等です。

1. $U$ は限外フィルターです。
2. $U$ は最大のフィルターです。$S$ のフィルターには、適切なサブセットとして $U$ が含まれません。
3. すべての $A, B \subseteq S$、$A \cup B \in U$ の場合は、$A \in U$ または $B \in U$。
:::

::: proof
*1 は 3 を意味します。* $A \cup B \in U$ および $A \notin U$ とします。次に、$S \setminus A \in U$、つまり $(A \cup B) \cap (S \setminus A) \in U$ です。このセットは $B$ のサブセットであるため、$B \in U$ になります。

*3 は 1 を意味します。* 各 $A \subseteq S$、$A \cup (S \setminus A) = S \in U$。つまり、$A \in U$または$S \setminus A \in U$です。

*1 は 2 を意味します。* $G$ を $U \subseteq G$ を持つフィルターとし、$A \in G$ とします。 $A \notin U$なら$S \setminus A \in U \subseteq G$、$\emptyset = A \cap (S \setminus A) \in G$と矛盾します。つまり$G = U$。

*2 は 1 を意味します。* $U$ を最大とし、$S \setminus A \notin U$ と仮定します。各 $B \in U$ は $A$ と一致します。$B \cap A = \emptyset$ の場合は、$B \subseteq S \setminus A$、$S \setminus A \in U$ となります。 $U$ の有限多数のメンバーの共通部分は $U$ にあります。したがって、$U \cup \{A\}$ には有限交差プロパティがあり、生成されるフィルターには $U$ と $A$ が含まれます。最大値では、このフィルターは $U$ なので、$A \in U$ になります。
:::

::: lean prop:club-ultrafilter-char
:::

::: proposition prop:club-finite-principal (主要な限外濾過装置)
$S$ 上の限外フィルター $U$ は、有限セットが含まれる場合にのみ主要です。次に、ポイント $a \in S$ の $U = \langle \{a\} \rangle$。特に、有限集合上の各限外フィルターが主要です。
:::

::: proof
$U = \langle A \rangle$ を限外フィルターとし、$a \in A$ とします。 $A$ に 2 番目のポイント $b$ がある場合、$\{a\}$ にも $S \setminus \{a\}$ にも $A$ は含まれません。したがって、$A = \{a\}$、および $A$ は有限です。

逆に、$A \in U$ を有限とします。次に、$A \ne \emptyset$、つまり $A = \{a_1\} \cup \dots \cup \{a_k\}$ と $k \ge 1$。 @prop:club-ultrafilter-char のパート 3 と $k$ の誘導により、$\{a_i\}$ の一部が $U$ に含まれます。続いて$\langle \{a_i\} \rangle \subseteq U$。フィルター $\langle \{a_i\} \rangle$ は限外フィルターであるため、パート 2 および $U = \langle \{a_i\} \rangle$ によって最大になります。
:::

::: lean prop:club-finite-principal
:::

したがって、$n$ ポイントを含むセットには、正確に $n$ ウルトラフィルターが含まれます。無限集合では、非主限外フィルターには有限集合が含まれないため、各有限集合が含まれます。つまり、フレシェ フィルターが含まれます。次の定理は、そのような限外フィルターが存在することを示しています。それには、Zorn の補題による選択公理が必要です。

::: theorem thm:club-ultrafilter-exists (限外フィルター補題)
選択公理を仮定します。 $S$ の各フィルター $F$ は、$S$ の限外フィルターに含まれています。
:::

::: proof
$P$ を、包含順に並べた、$F$ を含む $S$ 上のフィルターのセットとする。 $F$が含まれています。 $C$ を $P$ のチェーンとします。 $C$ が空の場合、$F$ は $C$ の上限になります。そうでない場合は、$G$ を $C$ のメンバーの結合とします。次に、$G$ には $F$ が含まれるため、$S \in G$、および $\emptyset$ が $C$ のメンバーに含まれていないため、$\emptyset \notin G$ になります。 $A \in G$ と $A \subseteq B$ の場合、$A$ は $C$ のメンバー $H$ に含まれるため、$B \in H \subseteq G$ になります。 $A, B \in G$ の場合、$C$ のメンバーの場合は $A \in H_1$ および $B \in H_2$。 $C$ はチェーンであるため、そのうちの 1 つにもう 1 つが含まれており、$A \cap B$ は大きい方にあります。したがって、$G$ はフィルターであり、$P$ の $C$ の上限です。

ゾーンの補題 (@thm:cho-zorn) により、$P$ は最大要素 $U$ を持ちます。 $U$ を含む各フィルターには $F$ が含まれるため、$P$ 内にあり、$U$ と等しくなります。したがって、$U$ は $S$ の最大フィルターであり、@prop:club-ultrafilter-char によるウルトラフィルターです。
:::

::: lean thm:club-ultrafilter-exists
:::

定理を $\omega$ のフレシェ フィルターに適用します。結果は、各有限セットを含む限外フィルター $U$ です。 $\omega \setminus A \in U$ 以来、有限集合 $A$ は含まれていません。 @prop:club-finite-principal により、$U$ は非プリンシパルになります。同じ引数が各無限セットに作用します。

この証明では、どのセットが $U$ にあるかはわかりません。 $E$ を偶数のセットとし、$\mathcal{F}$ をフレシェ フィルターとします。 $\mathcal{F} \cup \{E\}$ と $\mathcal{F} \cup \{\omega \setminus E\}$ は両方とも有限交差特性を持っています。したがって、一部の非主限外フィルターには $E$ が含まれ、別の限外フィルターには奇数が含まれます。この証明では、Zorn の補題による選択関数が使用されており、指定されたセットが $U$ に含まれるかどうかを決定するルールは提供されません。この意味で、主要でない限外フィルターを書き留めることはできません。この本の各フィルターは @thm:club-ultrafilter-exists から来ています。

*有限集合上の限外フィルタ。* セクション 9.1 のプログラムには限外フィルタもリストされています。各セットを決定するフィルターを保持します。

::: algorithm alg:club-ultrafilters (有限集合上の限外濾過器)
1. 入力: 数値 $n \le 4$
2. @alg:club-filters からの $S = \{0, \dots, n - 1\}$ 上の各フィルター $F$:
3. |各 $A \subseteq S$ の $A \in F$ または $S \setminus A \in F$ の場合:
4. | |出力$F$
:::

Go では、コード `a` のセットの補数はコード `full&^a` になります。ここで、`full` は $S$ のコードです。

```go file=examples/F3/filter/filter.go region=ultra
if !IsFilter(n, f) {
    return false
}
full := uint(1)<<n - 1
for a := uint(0); a <= full; a++ {
    if !f.Has(a) && !f.Has(full&^a) { // neither a nor S \ a
        return false
    }
}
return true
```

$n = 0, \dots, 4$ の場合、プログラムは $n$ 限外フィルターを検索します。 @prop:club-finite-principal が言うように、テストでは、各メンバーの交差部分に正確に 1 つの点があることが確認されます。

::: check chk:club-ultrafilters
1. $\{a, b, c\}$ の限外フィルターとそれぞれのメンバーをリストします。
2. $U$ を $\omega$ の非プリンシパル限外フィルターとします。これらのセットのうち、$U$ に含める必要があるのはどれですか? (a) $\omega \setminus \{5\}$。 (b) $\{n : n \ge 100\}$。 (c) 偶数。 (d) 素数。
3. @prop:club-ultrafilter-char のパート 3 が $\omega$ の Fréchet フィルターで失敗することを示します。
:::
