---
title: モストウスキー崩壊
---

各井戸順序は順序数 (@thm:wo-ordinal-type) と同型であるため、推移集合のメンバーシップはすべての井戸順序のモデルになります。このセクションでは、結果を適切な順序から十分に根拠のある関係に拡張します。先行関係によってそのポイントを区別する十分に根拠のある各関係は、推移集合のメンバーシップと同型です。

## 内外関係

推移集合 $T$ のメンバーシップには、拡張性の公理から導かれる特性があります。 $x \in T$ の場合、$\in$ の下の $x$ の前身は $x$ の要素であるため、$\operatorname{pred}_\in(x) = x$ になります。同じ先行点を持つ 2 つの点は等しいセットです。

::: definition def:tfr-extensional (内外関係)
セット $A$ のリレーション $R$ は、すべての $x, y \in A$、$\operatorname{pred}_R(x) = \operatorname{pred}_R(y)$ が $x = y$ を意味する場合、*拡張* になります。
:::

::: lean def:tfr-extensional
:::

::: example ex:tfr-extensional-examples (拡張性があるかどうか)
1. 推移性集合のメンバーシップは、拡張性の公理により拡張的です。
2. 秩序ある秩序は拡張的なものです。 $x < y$ の場合、$x$ は $y$ の前身であり、$x$ の前身ではありません。
3. セット $A = \{\emptyset, \{\{\emptyset\}\}\}$ のメンバーシップは拡張的ではありません。 $\{\emptyset\} \notin A$ 以降、その 2 つの要素には $A$ に先行する要素がありません。集合 $A$ は推移的ではありません。
4. $\{a, b, c\}$ と $a \mathrel{R} c$ および $b \mathrel{R} c$ の関係は拡張的ではありません。$a$ と $b$ には両方とも先行するものがありません。
:::

## 崩壊

::: theorem thm:tfr-mostowski (モストウスキー崩壊)
$R$ を、集合 $A$ に対する十分に根拠のある拡張関係とする。次のような推移集合 $T$ と全単射 $\pi : A \to T$ が 1 つだけ存在します。
$$ y \mathrel{R} x \iff \pi(y) \in \pi(x) \quad \text{for all } x, y \in A . $$
これは再帰 $\pi(x) = \{\pi(y) : y \mathrel{R} x\}$ によって与えられます。
:::

::: lean thm:tfr-mostowski
:::

マップ $\pi$ は $(A, R)$ の **モストウスキー崩壊** であり、$T$ は $R$ が崩壊する推移集合です。 @fig:tfr-mostowski は 5 点の関係について計算します。

::: figure fig:tfr-mostowski {fig=f3-tfr-mostowski width=0.75}
左: $y \mathrel{R} x$ の場合、$y$ から $x$ への矢印が付いた、十分に根拠のある外延関係 $R$。そうです、カラーで、その崩壊です。ポイント $a$ には先行がなく、$0 = \emptyset$ になります。次に、$b$ は $\{0\} = 1$ に、$c$ は $\{1\}$ に、$d$ は $\{0, 1\} = 2$ に、$e$ は $\{\{1\}, 2\}$ に進みます。右側の各矢印は $\in$ を意味します。
:::

::: proof
@thm:tfr-recursion-wf によって、$A$ と $\pi(x) = \{\pi(y) : y \mathrel{R} x\}$、および $G(x, g) = \operatorname{ran} g$ には関数 $\pi$ が 1 つだけ存在します。 $T = \pi[A]$、交換でセットとさせて頂きます。

*$T$は推移的です。* $\pi(x) \in T$の要素は、一部の$y \mathrel{R} x$および$\pi(y) \in T$では$\pi(y)$になります。

*$\pi$ は、$T$ の定義により、$T$* 上にあります。

*$y \mathrel{R} x$ は、$\pi$ の定義により、$\pi(y) \in \pi(x)$* を意味します。

証明の残りの部分では、$R$ が外延的であることを使用します。つまり、$\pi$ は単射的であり、$\pi(y) \in \pi(x)$ は $y \mathrel{R} x$ を暗黙的に示し、$T$ と $\pi$ は一意です。これらを @exr:tfr-mostowski-proof で @prop:tfr-well-founded-induction によって証明します。
:::

拡張性がない場合、再帰は依然として $\pi$ を定義し、$T = \pi[A]$ は依然として推移的なセットです。ただし、$\pi$ は単射である必要はありません。 @fig:tfr-non-extensional は最小の場合を示します。

::: figure fig:tfr-non-extensional {fig=f3-tfr-non-extensional width=0.62}
外延的ではない、十分に根拠のある関係。ポイント $a$ と $b$ には同じ先行ポイントがあり、何もないため、折りたたみによって両方が $\emptyset$ に送信され、$c$ が $\{\emptyset\}$ に送信されます。崩壊は単射的ではありません。$c$ には 2 つの先行要素がありますが、$\{\emptyset\}$ には 1 つの要素があります。
:::

::: example ex:tfr-collapse-well-order (秩序の崩壊)
$(W, <)$ を順序どおりにしましょう。これは十分に根拠があり拡張的であるため、推移集合 $T$ への崩壊 $\pi$ を持ちます。 $\pi$ は $(W, <)$ から $(T, \in)$ への同型であるため、集合 $T$ は $\in$ によって適切に順序付けされているため、順序数、つまり $W$ の順序タイプになります。これは @thm:wo-ordinal-type の 2 番目の証明で、式 $\pi(x) = \{\pi(y) : y < x\}$ は、点の順序数がその下の点の順序数の集合であることを示しています。
:::

## 崩壊の計算

有限関係の場合、崩壊は有限の計算です。画像 $\pi(x)$ は遺伝的に有限な集合であり、それを @sec:zfc-hereditarily-finite からのアッカーマン コードとして保存します。個別の集合の集合 $\{s_1, \dots, s_k\}$ のコードは $2^{c(s_1)} + \dots + 2^{c(s_k)}$ です。プログラムはランク順にポイントを取得するため、$x$ の前任者のコードは、$x$ に到達した時点でわかります。

::: algorithm alg:tfr-collapse (モストウスキーは暗号として崩壊する)
1. @alg:tfr-rank でランクを計算します。サイクルがある場合は停止します
2. 各ポイント $x$ について、ランクの昇順で次のようになります。
3. $\quad$ は $c = 0$、$\emptyset$ のコードをさせます
4. $x$ の各先行 $y$ の $\quad$: $c$ のビット $c(\pi(y))$ を 1 に設定します。
5. $\quad$ セット $c(\pi(x)) = c$
6. コードを返します。 $R$ は、それらが別個である場合にのみ拡張されます。
:::

```go file=examples/F3/wf/wf.go region=collapse
for _, x := range order { // increasing rank
    c := new(big.Int) // the code of the empty set
    for _, y := range r.Pred[x] {
        if !pi[y].IsInt64() || pi[y].Int64() >= 1<<24 {
            return nil, ErrTooLarge
        }
        c.SetBit(c, int(pi[y].Int64()), 1) // add the member pi(y)
    }
    pi[x] = c
}
```

ビットを 2 回設定しても何も変わりません。したがって、@fig:tfr-non-extensional のように、同じイメージを持つ 2 つの先行画像が 1 つの要素を与えます。 @fig:tfr-mostowski の関係の場合、コードは $0, 1, 2, 3$ および $2^2 + 2^3 = 12$ です。テストは、コードが $2^{16}$ より下にある各推移的セットのメンバーシップを取得し、折りたたみによってその要素のコードが返されることを確認します。推移集合上の $\in$ の崩壊が恒等式です。また、ランダムな関係についても、関係が外延的である場合にコードが正確に区別できるかどうかをチェックします。

## なぜ崩壊が重要なのか

この定理は、集合上の十分に根拠のある外延関係は、同型に至るまで、推移集合のメンバーシップであると述べています。これは、集合論のモデルの研究に入る形です。 $\in$ の代わりに十分に根拠のある外延関係を持つモデルは、真の $\in$ を持つ推移集合で置き換えることができます。 Mathlib にはモストウスキー崩壊がありませんが、その代わりに何があるかはセクション 4.7 に記載されています。

::: check chk:tfr-mostowski
1. $\{a, b, c\}$ と $a \mathrel{R} b$、$a \mathrel{R} c$、$b \mathrel{R} c$ の関係は拡張的ですか?その崩壊を計算します。
2. $\{a, b, c, d\}$ と $a \mathrel{R} b$、$b \mathrel{R} c$、および $a \mathrel{R} d$ の関係の崩壊を計算します。崩壊は単射ですか？
3. $R$ が外延的でない場合でも、崩壊のイメージが常に推移的な集合であるのはなぜですか?
:::
