---
title: スケルトン
---

最後のセクションの例では、カテゴリを、同型オブジェクトの各クラスに 1 つのオブジェクトを含む小さなカテゴリに置き換えました。これはどのカテゴリでも機能します。

## 骨格圏と骨格

::: definition def:eqv-skeleton (スケルトンカテゴリー、スケルトン)
カテゴリ内の任意の 2 つの同型オブジェクトが等しい場合、そのカテゴリは **骨格カテゴリ** です。カテゴリ $\mathcal{C}$ の **スケルトン** は、スケルトンであり、$\mathcal{C}$ の各オブジェクトと同型のオブジェクトを含む、$\mathcal{C}$ の完全なサブカテゴリ $\mathcal{S}$ です。
:::

::: lean def:eqv-skeleton
:::

したがって、スケルトンには、$\mathcal{C}$ の同型オブジェクトの各クラスに 1 つのオブジェクトと、これらのオブジェクト間の $\mathcal{C}$ のすべての射が含まれます。

::: example ex:eqv-skeletons (スケルトン)
1. *セット。* セット $\{0, 1, \dots, n - 1\}$ ($n \ge 0$ の場合) の $\mathsf{FinSet}$ の完全なサブカテゴリはスケルトンです。 2 つの有限集合は、要素の数が同じ場合に正確に同型です。
2. *スペース。* スペース $K^n$ の $\mathsf{FinVect}_K$ の完全なサブカテゴリは、次元的にはスケルトンです。 @thm:eqv-mat-vect の関手 $M$ は、$\mathrm{Mat}_K$ のオブジェクトからそれに全単射したものであり、完全に忠実です。したがって、このスケルトンは @prop:eqv-iso-bijective による $\mathrm{Mat}_K$ と同形です。
3. *注文。* 部分的な注文は @prop:cat-poset-iso によって骨格化されます。プレオーダー $P$ の場合、$P$ の順序を持​​つクラスの代表のセットはスケルトンであり、@ex:eqv-preorder のポーズセット $P/{\sim}$ と同型です。
4. *グループイド。* 1 つのセット $[n]$ 上の $\mathcal{B}_n$ の完全なサブカテゴリは、$\mathcal{B}_n$ のスケルトンです。カテゴリ$\mathsf{B}S_n$です。
:::

## すべてのカテゴリはスケルトンに相当します

::: theorem thm:eqv-skeleton (スケルトン定理)
すべてのカテゴリ $\mathcal{C}$ にはスケルトンがあり、$\mathcal{C}$ にスケルトン $\mathcal{S}$ が含まれることはカテゴリの等価性です。 $\mathcal{C}$ の任意の 2 つのスケルトンは同形です。
:::

::: proof
オブジェクトの同型は、@prop:cat-iso-compose による同値関係です。各クラスで 1 つのオブジェクトを選択し、大きな $\mathcal{C}$ (@sec:eqv-equivalence) のクラスを選択し、選択したオブジェクトの完全なサブカテゴリを $\mathcal{S}$ にします。選択された 2 つの異なるオブジェクトは異なるクラスに存在するため、$\mathcal{S}$ はスケルトンであり、$\mathcal{C}$ の各オブジェクトはそのクラスの選択されたオブジェクトと同型です。つまり、$\mathcal{S}$ はスケルトンです。

$\mathcal{S}$ を任意のスケルトンとします。 $\mathcal{S}$ は完全なサブカテゴリであり、$\mathcal{C}$ の各オブジェクトは $\mathcal{S}$ のオブジェクトと同型であるため、その包含関手 $I$ は完全に忠実です。 @thm:eqv-criterion とは、$I$ が同等です。

$\mathcal{S}'$ を 2 番目のスケルトンとし、$I'$ を含めます。 @prop:eqv-inverse と @prop:eqv-compose により、等価 $F \colon \mathcal{S} \to \mathcal{S}'$ が存在します。これは、$I$ と $I'$ の逆等価の合成です。 @thm:eqv-criterion により、$F$ は完全に忠実であり、$\mathcal{S}'$ の各オブジェクトはいくつかの $F(X)$ と同型であり、したがって $\mathcal{S}'$ が骨格であるため、それに等しいです。したがって、$F$ はオブジェクトに対して全射法です。 $F(X) = F(X')$ の場合、$X \cong X'$ by @lem:eqv-reflect、つまり $X = X'$、$\mathcal{S}$ はスケルトンです。したがって、$F$ はオブジェクトの全単射であり、@prop:eqv-iso-bijective による同型写像です。
:::

::: lean thm:eqv-skeleton
:::

同じ議論は、2 つの骨格圏間の等価性は同型であるという一般的な事実を証明します。次に、@exr:eqv-skeletons-iso は、スケルトンが同型である場合、2 つのカテゴリが正確に同等であることを示します。したがって、圏は等価性まではスケルトンによって認識され、スケルトンは同型まで認識されます。 @fig:eqv-skeleton は、有限集合のスケルトンを示します。

::: figure fig:eqv-skeleton {fig=f6-eqv-skeleton width=0.85}
最大 3 つの要素を含むセットに対して描画された、有限セットのスケルトン。左: 要素の数によってグループ化されたいくつかの有限セット。右: $n$ ごとに 1 つのセット $\{0, \dots, n - 1\}$ を持つスケルトン。$m$ から $n$ (つまり $n^m$) までのマップの数がラベル付けされています。プログラムは、セット $\{0, \dots, n - 1\}$ と $n \le 4$ の間のすべてのマップを構築し、$m$ から $n$ および $499$ までの $n^m$ がすべて存在することを確認し、これらのセットのうち 2 つが同型でないことを確認します。
:::

スケルトンはカテゴリよりも小さく、多くの場合、はるかに小さいです。 $\mathsf{FinSet}$ には適切なオブジェクト クラスがあり、そのスケルトンには自然数ごとに 1 つのオブジェクトがあります。スケルトンによって数えることも可能になります。 $\mathsf{FinSet}$ のスケルトンには、$m$ から $n$ までの $n^m$ 射があり、空のマップの $0^0 = 1$ があります。

スケルトンには値段がつきます。各クラスで選択が必要ですが、その選択は自然なものではありません。小さなカテゴリの場合、これが選択される公理です。 Mathlib では、`Skeleton` のオブジェクトは同型オブジェクトのクラスであり、`Quotient.out` は射の各クラスのメンバーを選択します。予約注文の場合、`ThinSkeleton` がクラスのポーズセットであり、選択する必要はありません。

## スケルトンの計算

有限カテゴリの場合、@thm:eqv-skeleton がアルゴリズムです。関数 `Classes` は、逆射による射を検索することにより、オブジェクトを同型オブジェクトのクラスに分類します。次に、`Skeleton` は、各クラスの最初のオブジェクトと、保持されているオブジェクト間のすべての射を保持し、それらに番号を付け直します。

::: algorithm alg:eqv-skeleton (有限カテゴリのスケルトン)
1. オブジェクトを同型オブジェクトのクラスに分類し、各クラスの最初のオブジェクトを保持します。
2. $\mathcal{C}$ の各射 $f$ について
3. |ソースとターゲットが保持されている場合は、$f$ を保持し、新しい番号を付けます。
4. 保持されたオブジェクトのアイデンティティは保持された射です
5. 2 つの保持された射の合成は、$\mathcal{C}$ のそれらの合成の新しい数です。
:::

::: lean alg:eqv-skeleton
:::

```go file=examples/F6/equiv/equiv.go region=skeleton
var reps []int // the chosen object of each class
for _, cl := range Classes(c) {
    reps = append(reps, cl[0])
}
where := map[int]int{} // object of c -> object of the skeleton
for i, x := range reps {
    where[x] = i
}
s := &fincat.Cat{Objects: len(reps), Id: make([]int, len(reps))}
var keep []int         // morphism of the skeleton -> morphism of c
index := map[int]int{} // morphism of c -> morphism of the skeleton
for f := 0; f < c.Morphisms(); f++ {
    x, okx := where[c.Src[f]]
    y, oky := where[c.Tgt[f]]
    if okx && oky { // full: every morphism between chosen objects
        index[f] = len(keep)
        keep = append(keep, f)
        s.Src = append(s.Src, x)
        s.Tgt = append(s.Tgt, y)
        s.Names = append(s.Names, c.Name(f))
    }
}
for i, x := range reps {
    s.Id[i] = index[c.Id[x]]
}
s.Comp = make([][]int, len(keep))
for g := range keep {
    s.Comp[g] = make([]int, len(keep))
    for f := range keep {
        s.Comp[g][f] = fincat.None
        if s.Tgt[f] == s.Src[g] {
            s.Comp[g][f] = index[c.Comp[keep[g]][keep[f]]]
        }
    }
}
```

2 つの保持された射の合成には保持されたソースとターゲットがあるため、保持され、サブカテゴリは合成の下で閉じられます。テスト `TestGroupoidWithTwoClasses` は、$x$ と $y$ が両方とも $3$ よりも低いか、両方とも $3$ 以上である場合に、$x \le y$ を持つ 6 つのオブジェクトの事前注文を取得します。 2 つのクラスがあります。スケルトンには 2 つのオブジェクトと 2 つの射、つまり恒等があり、`IsEquivalence` は包含が等価であることを確認します。テスト `TestDivisorsOfTwelveAreSkeletal` は、$12$ の約数のポセットが独自のスケルトンであることを確認します。

::: check chk:eqv-skeleton
1. 最大 $4$ の次数の有限群の圏とすべての準同型写像のスケルトンを説明します。オブジェクトはいくつありますか?
2. モノイド $M$ の圏 $\mathsf{B}M$ はスケルトンですか?
3. $\mathcal{C}$ を、2 つのオブジェクト $a$、$b$ と、任意の 2 つのオブジェクト間に正確に 1 つの射を含むカテゴリとします。 $\mathcal{C}$のスケルトンとは何ですか？
:::
