---
title: 有限のポセットを使用した計算
---

コンピューターはモデルに対して汎用フィルターを構築できません。しかし、構築の各ステップを実行でき、有限ポセットについてはすべてのアンチチェーンとすべての通常のオープン セットをリストできます。プログラムは`examples/F9/posets`にあります。

## 工事の様子

$\operatorname{Fn}(\omega, 2)$ の条件は、基数 3 の数値を取得します。$k$ の場所の数字は、$k$ がドメイン内にない場合は $0$、ドメイン内にある場合は $1 + p(k)$ になります。たとえば、$\{(1, 1)\}$ の番号は $2 \cdot 3 = 6$ です。したがって、すべての条件がリストを形成し、必要なことを行う最初の条件を選択できます。選択の余地はありません。

::: algorithm alg:fpos-generic (有限個の高密度セット用のフィルター)
入力: 条件 $p_0$ と、密集合 $D_1, \dots, D_n$ または $\operatorname{Fn}(\omega, 2)$ をテストします。出力: $p_0 \ge p_1 \ge \dots \ge p_n$ を $p_k \in D_k$ で条件付けします。

1. $p = p_0$を設定します。
2. $k = 1, \dots, n$の場合:
1. go through the conditions $q$ in the order of their numbers, and stop at the first $q$ with $q \le p$ and $q \in D_k$;
2. $p = q$ を設定し、$p$ を $p_k$ として出力します。
:::

Each search comes to an end since $D_k$ is dense.フィルターは$\{q : p_n \le q\}$です。 For infinitely many dense sets the same steps give a sequence without end. In the program `Decode(n, 2)` is the condition with the number `n`.

```go file=examples/F9/posets/cohen.go region=generic
p := start
for _, d := range dense {
    n := 0
    for !Decode(n, 2).Extends(p) || !d.Has(Decode(n, 2)) {
        n++
    }
    p = Decode(n, 2)
    run = append(run, p)
}
```

For the five demands of @ex:fpos-run the program gives the table there, from $\emptyset$ to $110001$.

## アンチチェーンと通常のオープンセット

In a finite poset we number the conditions, and we store a set of conditions as a number whose bits say which conditions are in it.各条件について $p$ を $n(p) = \{q \in \mathbb{P} : q \perp p\}$ にします。

To list the antichains, we add conditions in the order of their numbers. With an antichain $a$ we keep the set `free` of all conditions that are incompatible with each member of $a$. It is the intersection of the sets $n(p)$ for $p \in a$. The antichain is maximal if and only if `free` is empty.

```go file=examples/F9/posets/posets.go region=antichains
// a is an antichain, free is the set of the conditions that are incompatible with each member of a.
var grow func(a, free uint64, from int)
grow = func(a, free uint64, from int) {
    visit(a, free == 0)
    for p := from; p < P.Len(); p++ {
        if free>>p&1 == 1 {
            grow(a|1<<p, free&neg[p], p+1)
        }
    }
}
grow(0, P.All(), 0)
```

The regular open sets come from the same sets $n(p)$.

::: proposition prop:fpos-regular-open-finite (矛盾した条件からの通常のオープンセット)
$\mathbb{P}$ を強制法ポーズセットとします。 A set $U \subseteq \mathbb{P}$ is regular open if and only if $U = \{q \in \mathbb{P} : q \perp a \text{ for all } a \in A\}$ for some $A \subseteq \mathbb{P}$.
:::

::: proof
$U$ が通常オープンの場合、$W = \neg U$ (@lem:fpos-regular-open) の場合は $U = \neg W$、$\neg W = \{q : q \perp a \text{ for all } a \in W\}$ になります。ここで、$A$ を任意のセットにします。条件は、$\mathord{\downarrow} A$ のすべての要素と互換性がない場合に限り、すべての $a \in A$ と互換性がありません。したがって、$A$ のセットは $\neg \mathord{\downarrow} A$ であり、これは通常のオープンです。
:::

したがって、プログラムはポーズセット全体、つまりセットのない交差部分から開始し、$p$ の $n(p)$ との交差部分を次々に追加します。

```go file=examples/F9/posets/posets.go region=regular
list := []uint64{P.All()}
seen := map[uint64]bool{P.All(): true}
for p := range P.Down {
    n := P.Neg(p)
    for _, a := range list { // the sets that the conditions before p give
        if b := a & n; !seen[b] {
            seen[b] = true
            list = append(list, b)
        }
    }
}
```

|ポーズ |条件 |アンチチェーン |最大のもの |レギュラーオープンセット |原子 |
|---|---|---|---|---|---|
| $\{\mathbb{1}, a, b\}$ と $a \perp b$ | 3 | 5 | 2 | 4 | 2 |
| $\operatorname{Fn}(1, 3)$ | 4 | 9 | 2 | 8 | 3 |
|高さ 2 の二分木 | 7 | 26 | 5 | 16 | 4 |
| $\operatorname{Fn}(2, 2)$ | 9 | 35 | 8 | 16 | 4 |
| $\operatorname{Fn}(3, 2)$ | 27 | 2089年 | 154 | 256 | 8 |

アンチチェーンは空のものと 1 つの要素のアンチチェーンで数えられます。セクション 4.7 で予測されているように、高さ 2 のツリーは $\operatorname{Fn}(2, 2)$ と同じ補完を持ちますが、他のアンチチェーンが異なります。

各行の通常の開集合の数は $2^a$ です。ここで、$a$ は原子の数です。有限のブール代数はその原子の集合のすべての部分集合の代数であるため、これは有限のポーズセットごとに当てはまります。有限ポセットの場合、各汎用フィルターは 1 つの原子に属し、それらはすべて $M$ にあります。新しいオブジェクトは無限のポーズセットからのみ生成されます。

::: check chk:fpos-computing
1. $\operatorname{Fn}(\omega, 2)$ のどの条件に 19 という数字がありますか? $\{(0, 1), (2, 0)\}$ がある番号はどれですか?
2. $a \perp b$ を含むポーズセット $\{\mathbb{1}, a, b\}$ では、セット $n(\mathbb{1})$、$n(a)$、$n(b)$ とそれらのすべての交差を与えます。
3. 一般に、一部の $D_k$ が密でない場合、アルゴリズムが停止しないのはなぜですか?
:::
