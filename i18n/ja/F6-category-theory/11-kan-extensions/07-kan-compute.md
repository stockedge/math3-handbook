---
title: コンピュータによる漢拡張
---

有限カテゴリでは、点ごとの公式はアルゴリズムです。パッケージ `kan` は、第 1 章のパッケージ `fincat` のテーブルに有限カテゴリを格納し、第 5 章の `finlim.Diagram` として有限集合への関手を格納します。パッケージ `finlim` の限界と限界によって Lan と Ran を計算します。

## カンマカテゴリ

$K \colon \mathcal{C} \to \mathcal{D}$ を有限カテゴリ間の関手とし、$d$ を $\mathcal{D}$ のオブジェクトとします。カンマ カテゴリ $(K \downarrow d)$ は、オブジェクトとして $(c, a)$ と $c$ のペア、$\mathcal{C}$ と $a \colon K(c) \to d$ のオブジェクトを持ちます。射ＺＸＱ８ＱＸＺは、ＺＸＱ１１ＱＸＺの構成表における検定に合格するＺＸＱ１０ＱＸＺの射ＺＱ９ＱＸＺである。

::: algorithm alg:kan-comma (有限関手のカンマ圏)
1. $\mathcal{C}$ の各オブジェクト $c$ と各 $a \colon K(c) \to d$
2. |オブジェクト $(c, a)$ を追加します
3. オブジェクトの各ペア $(c_i, a_i)$、$(c_j, a_j)$、および各 $h \colon c_i \to c_j$
4. | $a_j \circ K(h) = a_i$ の場合、射 $h$ を $(c_i, a_i)$ から $(c_j, a_j)$ に追加します。
5. $\mathcal{C}$ のように射を構成し、カテゴリを返します。
:::

::: lean alg:kan-comma
:::

$(d \downarrow K)$ の場合、オブジェクトは $a \colon d \to K(c)$ を使用し、4 行目のテストは $K(h) \circ a_i = a_j$ です。

オブジェクトは $O(|\mathcal{C}_0| \, |\mathcal{D}_1|)$ ステップを実行し、カンマ カテゴリの $n$ オブジェクトの射は $O(n^2 \, |\mathcal{C}_1|)$ になります。

## 左右のカン拡張

関数 `Lan` は、各オブジェクト $d$ に @eq:kan-pointwise を適用します。 @sec:lim-general の関数 `Colimit` を使用して $F \circ P_d$ のコリミットを計算します。これは、@alg:lim-coeq が行うようにペアのクラスを結合します。射 $g \colon d \to e$ は、@thm:kan-pointwise の証明のようにクラスに作用します。

::: algorithm alg:kan-lan (点別公式による左Kan拡張)
1. $\mathcal{D}$ の各オブジェクト $d$
2. | @alg:kan-comma による $(K \downarrow d)$ のビルド
3. | $L(d)$ を $F \circ P_d$ の極限とし、$[(c, a), x]$ と $x \in F(c)$ のペアを @prop:lim-set の関係までとします。
4. $\mathcal{D}$ の各射 $g \colon d \to e$ について
5. | $L(g)[(c, a), x] = [(c, g \circ a), x]$を設定
6. $\eta_c(x) = [(c, 1_{K(c)}), x]$ にして、$(L, \eta)$ を返す
:::

::: lean alg:kan-lan
:::

```go file=examples/F6/kan/kan.go region=lan
for d := 0; d < D.Objects; d++ {
    commas[d] = Over(K, d)
    class[d], offset[d], L.Size[d] = restrict(commas[d], F).Colimit()
}
for g := 0; g < D.Morphisms(); g++ { // g: d → e sends [(c, a), x] to [(c, g ∘ a), x]
    d, e := D.Src[g], D.Tgt[g]
    L.Map[g] = make([]int, L.Size[d])
    for i := range commas[d].C {
        c, a := commas[d].C[i], commas[d].A[i]
        j := commas[e].Index(c, D.Comp[g][a])
        for x := 0; x < F.Size[c]; x++ {
            L.Map[g][class[d][offset[d][i]+x]] = class[e][offset[e][j]+x]
        }
    }
}
```

5 行目は明確に定義されています。$(K \downarrow d)$ の $(c, a)$ から $(c', a')$ への射 $h$ は、$(K \downarrow e)$ の $(c, g \circ a)$ から $(c', g \circ a')$ への射でもあります。 `Ran` はデュアル機能です。互換性のあるファミリを @alg:lim-finset ごとにリストします。

::: algorithm alg:kan-ran (点別公式による右Kan拡張)
1. $\mathcal{D}$ の各オブジェクト $d$
2. | $(d \downarrow K)$ をビルドし、$R(d)$ を $F \circ P_d$ の制限内のファミリー $(x_{(c, a)})$ のセットにする
3. $\mathcal{D}$ の各射 $g \colon d \to e$ と各族 $t \in R(d)$ について
4. | $R(g)(t)$ を、$(e \downarrow K)$ の各オブジェクト $(c, a)$ にあるエントリ $t_{(c, a \circ g)}$ を持つファミリーとします。
5. $\varepsilon_c(t) = t_{(c, 1_{K(c)})}$ にして、$(R, \varepsilon)$ を返す
:::

::: lean alg:kan-ran
:::

関数 `Nats` は、マップのすべてのファミリーを検索して、2 つの関手間の有限集合への自然変換をリストします。これを使用して、`IsLan` は、指定された関手 $S$ に対して、$\beta \mapsto \beta K \circ \eta$ が @eq:kan-left と同様に全単射であることをチェックします。関数 `IsRan` はデュアル マップ $\beta \mapsto \varepsilon \circ \beta K$ をチェックします。検索は $|S(d)|^{|L(d)|}$ として増大するため、テストでは最大 $3$ 要素のセットが使用されます。

## 誘導された G セット

置換のグループ $G$ のサブグループ $H$ の場合、関数 `Induced` は @eq:kan-induced の $G \times_H X$ を構築します。 $(g, x)$ のペアに $g |X| + x$ として番号を付け、@alg:lim-coeq と同様に、クラスを Union-find 構造でマージします。

::: algorithm alg:kan-induced (Induced G-set) {lean="none: the output is the induced G-set of the theorem on induced G-sets, which has no Lean form yet"}
1. $G \times X$ の各ペア $(g, x)$ に対して 1 つのクラスを作成します
2. $g \in G$、$h \in H$、$x \in X$ごとに
3. | $(g h, x)$ と $(g, h \cdot x)$ のクラスをマージします。
4. $g'$ は、$(g, x)$ のクラスを $(g' g, x)$ のクラスに送信し、クラスを返します。
:::

関数 `Coinduced` は、各右剰余類 $H g$ の 1 つの要素 $g$ を選択し、これらの要素の値によってマップ $\varphi$ をリストし、$|X|^{[G : H]}$ マップを見つけます。

## テスト

`kan_test.go` のテストは、小さなケースに関するこの章の結果をチェックします。

1. $0 < 2$ および $1 < 2$ を持つポセットと、それがチェーン $0 < 1 < 2$ に含まれる場合、カテゴリ $(K \downarrow d)$ には、@fig:kan-comma と同様に、$1$、$2$、および $3$ オブジェクトと、$1$、$2$、および $5$ 射が含まれます。
2. 恒等関数に沿って、両方の拡張機能は $\eta$ および $\varepsilon$ 全単射を使用して $F$ を返します。
3. $S_3$ の $H = \{e, (1\,2)\}$ の場合、誘導された $G$ セットにはスワップとトリビアル アクションの $6$ 要素があり、共誘導されたセットには $2^3 = 8$ 要素があります。 Lan と Ran に沿った $\mathsf{B}H \to \mathsf{B}G$ は同じサイズになります。
4. $\mathsf{1}$ への関手に沿って、Lan と Ran は @prop:kan-limits のコリミットと極限を与えます。
5. 離散カテゴリ $\{0, 1\}$ を $\mathsf{2}$ に含めることに伴い、Lan と Ran は手作業で計算された @eq:kan-pointwise と一致します。
6. 小さなポーズセットのランダム関手の場合、`IsLan` と `IsRan` はすべての小さな $S$ に対して当てはまります。

もう 1 つのテストでは、コイコライザーをチェックします。 $\mathcal{C}$ を並列ペア $u, v \colon 0 \to 1$ とし、$\mathcal{D}$ に $0$ からの 2 つの合成を等しくする 1 つの射 $1 \to 2$ を持つ円錐点 $2$ を追加します。次に、$(K \downarrow 2)$ は $\mathcal{C}$ となり、テストでは $2$ の Lan と $50$ のマップのランダム ペア上の @alg:lim-coeq を比較します。

::: check chk:kan-compute
1. $K$ をチェーン $0 < 1 < 2$ の恒等関手とします。 $(K \downarrow 2)$ にはオブジェクトと射がいくつありますか?
2. $F(0) = \{0, 1\}$ と $F(1) = \{0, 1, 2\}$ とし、値のリストとして $F(u) = (0, 1)$ と $F(v) = (1, 2)$ を指定します。 Lan の円錐点にはいくつの要素がありますか?
3. @alg:kan-ran の 4 行目で $g \circ a$ ではなく $a \circ g$ が使用されるのはなぜですか?
:::
