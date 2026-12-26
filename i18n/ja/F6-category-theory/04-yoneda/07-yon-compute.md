---
title: プレシーブを使用した計算
---

有限カテゴリでは、この章の結果は有限ステートメントであり、プログラムはそれらをテストできます。パッケージ `yoneda` は、プレシーフ $F$ を有限カテゴリ $\mathcal{C}$ にテーブルとして格納します。集合 $F(x)$ は $\{0, \dots, n_x - 1\}$ であり、射 $f \colon x \to y$ ごとに、$F(f)$ の表に $F(y)$ の各要素の $F(x)$ の画像がリストされます。カテゴリは、第 1 章のパッケージ `fincat` から取得されます。

## プレシーブと自然な変換

関数 `Check` は、テーブル上の @def:yon-presheaf の法則をテストします。合成は逆になります。$F(g \circ f)$ は $F(f) \circ F(g)$ と等しくなければなりません。

::: algorithm alg:yon-presheaves (プレシーフを確認する)
1. 各射 $f \colon x \to y$ について
2. | $F(f)$ に、$F(y)$ の各要素に対して 1 つのエントリがあり、値が $F(x)$ であることを確認します。
3. 各オブジェクト $x$ について、$F(1_x)$ が ID であることを確認します。
4. コンポーザブル ペア $f$、$g$ ごとに、$i$ ごとに $F(g \circ f)(i) = F(f)(F(g)(i))$ をチェックします。
:::

::: lean alg:yon-presheaves
:::

```go file=examples/F6/yoneda/yoneda.go region=presheaf
for f := range C.Src { // F(f) goes from F(y) to F(x) for f: x → y
    x, y := C.Src[f], C.Tgt[f]
    if len(F.Map[f]) != F.Size[y] {
        return fmt.Errorf("yoneda: F(%s) does not start at F(%d)", C.Name(f), y)
    }
    for _, v := range F.Map[f] {
        if v < 0 || v >= F.Size[x] {
            return fmt.Errorf("yoneda: F(%s) does not land in F(%d)", C.Name(f), x)
        }
    }
}
for x := 0; x < C.Objects; x++ { // F(1_x) is the identity of F(x)
    for i, v := range F.Map[C.Id[x]] {
        if v != i {
            return fmt.Errorf("yoneda: F sends the identity of %d to a map that is not the identity", x)
        }
    }
}
for g := range C.Src { // F(g ∘ f) = F(f) ∘ F(g), in the reversed order
    for f := range C.Src {
        gf := C.Comp[g][f]
        if gf == fincat.None {
            continue
        }
        for i := range F.Map[g] {
            if F.Map[gf][i] != F.Map[f][F.Map[g][i]] {
                return fmt.Errorf("yoneda: F(%s ∘ %s) is not F(%s) ∘ F(%s)", C.Name(g), C.Name(f), C.Name(f), C.Name(g))
            }
        }
    }
}
```

関数 `Representable` は $\operatorname{Hom}(-, x)$ を構築します。 $y$ の要素は射 $y \to x$ であり、$\operatorname{Hom}(f, x)$ は $h$ を $h \circ f$ に送信します。関数 `Nats` は、検索によって $F$ から $G$ への自然な変換をリストします。マップ $F(x) \to G(x)$ のすべてのファミリーを試し、正方形が交換するファミリーを保持します。検索は遅いですが、米田補題を使用しないため、テストできます。

## 米田補題

関数 `Yoneda` は要素 $e \in F(x)$ から @thm:yon-lemma の変換 $\alpha^e$ を構築し、`Evaluate` は $\alpha_x(1_x)$ を読み取ります。

::: algorithm alg:yon-nat (要素の変換)
1. 各オブジェクト $y$
2. |各射 $h \colon y \to x$ について
3. | | $h$ を $F(h)(e)$ に送信
:::

::: lean alg:yon-nat
:::

```go file=examples/F6/yoneda/yoneda.go region=yoneda
for y := 0; y < C.Objects; y++ {
    alpha[y] = []int{}
    for _, h := range C.Hom(y, x) {
        alpha[y] = append(alpha[y], F.Map[h][e]) // h ↦ F(h)(e)
    }
}
```

テスト `TestYonedaRandom` は、並列ペアのプレシーブとして $200$ ランダム グラフを取得します。 $x = 0$ と $x = 1$ の場合、すべての変換 $\operatorname{Hom}(-, x) \Rightarrow F$ と `Nats` をリストし、2 つのことをチェックします。それらのうち $|F(x)|$ があり、それぞれが独自の値 $e = \alpha_x(1_x)$ に対して $\alpha^e$ であることです。これは、補助定理を知らない検索によって見つかった、補助定理の全単射です。テスト `TestCountsOnTwo` は、2 つの頂点とエッジ $0 \to 1$、$1 \to 0$、および $1 \to 1$ を持つグラフの $\mathsf{2}$ および `TestGraph` のプレシーフのカウントをチェックします。

## 要素のカテゴリ

関数 `Elements` は、@def:yon-elements のカテゴリを構築します。 $\mathcal{C}$ の各射 $f \colon y \to x$ と各要素 $i \in F(x)$ は 1 つの射 $(y, F(f)(i)) \to (x, i)$ を与えます。このような 2 つの射は、$\mathcal{C}$ の射と同様に構成されます。

::: algorithm alg:yon-elements (要素のカテゴリ)
1. $(x, i)$ と $i \in F(x)$ のペアに番号を付けます。これらはオブジェクトです
2. 各オブジェクト $(x, i)$ および $\mathcal{C}$ の各射 $f \colon y \to x$
3. | $f$ に射 $(y, F(f)(i)) \to (x, i)$ を追加します
4. $g$ と $f$ 上の射の合成は、$g$ をターゲットとする $g \circ f$ 上の射です。
:::

::: lean alg:yon-elements
:::

```go file=examples/F6/yoneda/yoneda.go region=elements
var objs [][2]int
at := map[[2]int]int{} // the object (x, i) of the category of elements
for x := 0; x < C.Objects; x++ {
    for i := 0; i < F.Size[x]; i++ {
        at[[2]int{x, i}] = len(objs)
        objs = append(objs, [2]int{x, i})
    }
}
E := &fincat.Cat{Objects: len(objs), Id: make([]int, len(objs))}
mor := map[[2]int]int{} // the morphism over f with the target t
var over []int          // the morphism of C under each morphism of E
for t, o := range objs {
    for f := range C.Src {
        if C.Tgt[f] == o[0] { // f: y → x gives (y, F(f)(i)) → (x, i)
            mor[[2]int{f, t}] = len(E.Src)
            E.Src = append(E.Src, at[[2]int{C.Src[f], F.Map[f][o[1]]}])
            E.Tgt = append(E.Tgt, t)
            E.Names = append(E.Names, C.Name(f))
            over = append(over, f)
        }
    }
    E.Id[t] = mor[[2]int{C.Id[o[0]], t}]
}
m := len(E.Src)
E.Comp = make([][]int, m)
for g := 0; g < m; g++ {
    E.Comp[g] = make([]int, m)
    for f := 0; f < m; f++ {
        E.Comp[g][f] = fincat.None
        if E.Tgt[f] == E.Src[g] {
            E.Comp[g][f] = mor[[2]int{C.Comp[over[g]][over[f]], E.Tgt[g]}]
        }
    }
}
```

結果は `fincat.Cat` なので、その法則は第 1 章の `Check` によってチェックされます。関数 `Terminal` はその終端オブジェクトをリストし、`Universal` は $F$ の普遍要素を $e$ としてリストします ($\alpha^e$ は各オブジェクトでの全単射です)。テスト `TestElements` は、$200$ ランダム グラフと 2 つの表現可能なグラフで @thm:yon-elements をチェックします。2 つのリストはそれぞれ同じです。テスト `TestActionGroupoid` は @fig:yon-elements をビルドします。 3 つの点に作用する $S_3$ については、それぞれ逆を持ち、終端オブジェクトのない $18$ 射を見つけます。また、それ自体に作用する $S_3$ については、6 つの終端オブジェクトを持つ $36$ 射を見つけます。

::: check chk:yon-compute
1. `Elements` は並列ペア上で $\operatorname{Hom}(-, 1)$ に対して射をいくつ構築しますか?
2. $|F(0)| = m$ および $|F(1)| = n$ との並列ペア上のプレシーフ $F$ の場合、`Nats(F, F)` はマップのファミリーをいくつ試行しますか?
:::
