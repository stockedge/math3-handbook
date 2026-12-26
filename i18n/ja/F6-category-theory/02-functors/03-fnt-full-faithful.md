---
title: 忠実で完全なファンクター
---

関手 $F \colon \mathcal{C} \to \mathcal{D}$ は、オブジェクト $X$ および $Y$ の各ペアに対して、ホム集合のマップを与えます。
$$ \mathcal{C}(X, Y) \to \mathcal{D}(F(X), F(Y)) , \qquad f \mapsto F(f) . $$
関手は、2 つの射を 1 つに送信することで射を失う可能性があり、イメージ間の射の一部のみにヒットすることで射を逃す可能性があります。これらのホームセットのマップは、オブジェクトのペアごとに 1 つずつあり、両方を測定します。

## 定義

::: definition def:fnt-full-faithful (忠実で、完全で、完全に忠実である)
関手 $F \colon \mathcal{C} \to \mathcal{D}$ は

1. 各マップ $\mathcal{C}(X, Y) \to \mathcal{D}(F(X), F(Y))$ が単射である場合の **忠実な関手**。
2. これらの各マップが全射である場合の **完全関手**。
3. これらの各マップが全単射である場合、**完全に忠実な関手**。
:::

::: lean def:fnt-full-faithful
:::

条件は、一度に 1 対のオブジェクトのホームセットのマップ上にあります。忠実な関手は 2 つの異なるオブジェクトを 1 つのオブジェクトに送信することができ、完全な関手はオブジェクトを見逃す可能性があります。したがって、忠実な関手は、$\mathcal{C}$ のすべての射に対して単射的である必要はありません。

::: example ex:fnt-full-faithful (忠実で充実した)
1. 忘却関手 $\mathsf{Grp} \to \mathsf{Set}$、$\mathsf{Ring} \to \mathsf{Set}$、$\mathsf{Top} \to \mathsf{Set}$ は忠実です。同じ端と同じ写像を持つ 2 つの準同型写像または連続写像は等しいです。満席ではありません。 $0$ と $1$ を交換するマップ $\mathbb{Z}/2 \to \mathbb{Z}/2$ は準同型ではありません。非離散トポロジの $\{0, 1\}$ から離散トポロジの $\{0, 1\}$ までのアイデンティティ マップは連続していません。
2. $\mathsf{Ab} \to \mathsf{Grp}$ は完全に忠実です。 $\mathsf{Ab}$ は完全なサブ圏であるため、アーベル群間の準同型射は $\mathsf{Ab}$ の射となります。完全なサブカテゴリを含めることは完全に忠実です。
3. $\pi_0 \colon \mathsf{Top} \to \mathsf{Set}$ は忠実ではありません。 $[0, 1]$ の ID と値 $0$ を持つ定数マップは、異なるマップ $[0, 1] \to [0, 1]$ です。区間には 1 つのパス コンポーネントがあるため、両方とも 1 点セットの恒等式に進みます。
4. 自由関手 $\mathsf{Set} \to \mathsf{Vect}_K$ は忠実であり、完全ではありません。塩基のマップが異なると、異なる線形マップが得られます。しかし、空ではない集合 $S$ の場合、集合のマップのイメージは各基底ベクトルを基底ベクトルに送信するため、ゼロ マップ $K^{(S)} \to K^{(S)}$ はイメージではありません。
:::

多くのカテゴリにはそのような関手が付属しているため、例の最初の部分には名前が付いています。

::: definition def:fnt-concrete (コンクリート部門)
**具体的なカテゴリ**は、カテゴリ $\mathcal{C}$ と忠実な関手 $U \colon \mathcal{C} \to \mathsf{Set}$ です。
:::

::: lean def:fnt-concrete
:::

具体的なカテゴリでは、$X$ から $Y$ までの射は、$U$ を介して、$U(X)$ から $U(Y)$ までの写像の一部です。これにより、第 1 章 (@ex:cat-concrete) の「構造を備えたセット」という表現が正確になります。 @exr:cat-freyd-outline のパート 2 の構造により、すべての小カテゴリが具体的になります。 Freyd は、尖った空間のホモトピー圏が具体的な [@freyd1970] ではないことを証明しました。

## 行列とベクトル空間

第 1 章のカテゴリ $\mathrm{Mat}_K$ は、オブジェクトとして数値 $n \ge 0$ を持ち、$n$ から $m$ (@def:cat-matrices) までの射として $K$ 上の $m \times n$ 行列を持ちます。行列は列ベクトルに作用し、この作用は $\mathsf{Vect}_K$ への関手になります。

::: proposition prop:fnt-mat-vect (行列は線形マップです)
$n$ を $K^n$ に送信し、行列 $m \times n$ を $A$ から $K^n$ から $K^m$ への線形マップ $x \mapsto Ax$ に送信するルールは、完全に忠実な関手 $\mathrm{Mat}_K \to \mathsf{Vect}_K$ です。
:::

::: proof
恒等行列は恒等マップと $(BA)x = B(Ax)$ を与えるため、ルールは関手になります。線形マップ $T \colon K^n \to K^m$ は、ちょうど 1 つの行列 $A$ の $x \mapsto Ax$ です。この行列の列は $T(e_1), \dots, T(e_n)$ (A1、@thm:matrix-of-map、その証明は任意のフィールド $K$ に対して機能します) です。したがって、ホーム集合の各マップは全単射です。
:::

::: lean prop:fnt-mat-vect
:::

関手は圏の同型ではありません。 $n$ 未満の次数の多項式など、$K^n$ ではない次元 $n$ の空間は、オブジェクトのイメージではありません。しかし、有限次元の各空間は画像と同型であり、第 3 章では、$\mathrm{Mat}_K$ と有限次元の空間を等価にするのにこれで十分であることを示しています。

## ホームセットを数える

有限カテゴリの場合、定義はオブジェクトの各ペアに対するテストです。つまり、射 $x \to y$ の画像を収集し、その数を射の数 $x \to y$ および $F(x) \to F(y)$ と比較します。

::: algorithm alg:fnt-full-faithful (ファンクターは忠実ですか?いっぱいですか？)
1. オブジェクトの各ペア $x, y$ と $\mathcal{C}$
2. | $I$ を $f \colon x \to y$ に対する $F(f)$ のセットとします。
3. | 2 つの射 $x \to y$ が同じイメージを持つ場合、$F$ は忠実ではありません
4. | $I$ の要素が $\mathcal{D}(F(x), F(y))$ より少ない場合、$F$ はいっぱいではありません
:::

::: lean alg:fnt-full-faithful
:::

```go file=examples/F6/functors/functors.go region=faithful
for x := 0; x < C.Objects; x++ {
    for y := 0; y < C.Objects; y++ {
        image := map[int]bool{}
        for _, f := range C.Hom(x, y) {
            if image[F.Mor[f]] {
                faithful = false // two morphisms x → y with the same image
            }
            image[F.Mor[f]] = true
        }
        if len(image) < len(D.Hom(F.Ob[x], F.Ob[y])) {
            full = false // a morphism F(x) → F(y) that is not an image
        }
    }
}
```

テスト `TestFullFaithful` は 2 つの小さなケースをチェックします。並列ペアから $\mathsf{2}$ への関手 (両方の並列矢印を 1 つの矢印 $0 \to 1$ に送信します) はフルであり、忠実ではありません。 $\mathsf{2}$ から並列ペアへの関手 (2 つの平行な矢印のいずれかに矢印を送る) は忠実であり、完全ではありません。

::: check chk:fnt-full-faithful
1. 忘れっぽい関手 $\mathsf{Ring} \to \mathsf{Ab}$ は忠実ですか?いっぱいですか？
2. 2 つの予約注文のカテゴリ間の関手は常に忠実です。なぜ？
3. アベル化関手 $\mathsf{Grp} \to \mathsf{Ab}$ は忠実ですか?
:::
