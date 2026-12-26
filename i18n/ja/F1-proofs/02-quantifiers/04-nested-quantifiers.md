---
title: ネストされた量指定子とその順序
---

The cards and doors of the opening had two quantifiers in a row. Let $P(c, d)$ be the predicate "the card $c$ opens the door $d$". The manager said $\forall d \, \exists c \, P(c, d)$: for each door there is a card that opens it.清掃員は $\exists c \, \forall d \, P(c, d)$ と言いました。各ドアを開けるカードがあります。 In this section you learn to read such statements, to decide their truth, and to see why the order matters.

## Reading from the left

Read a statement with nested quantifiers from left to right, one quantifier at a time. Each quantifier makes a statement about the predicate to its right, which still has the letters of the quantifiers further right.

::: example ex:quant-order-integers (整数の 2 次)
整数のペアでは、$P(x, y)$ を「$x < y$」とします。

1. $\forall x \in \mathbb{Z}, \; \exists y \in \mathbb{Z}, \; x < y$。 For each integer $x$, the statement $\exists y, \; x < y$ is true, with the witness $y = x + 1$.したがって、ステートメント全体は true です。各整数には、より大きな整数があります。
2. $\exists y \in \mathbb{Z}, \; \forall x \in \mathbb{Z}, \; x < y$。これは、ある整数 $y$ が各整数よりも大きいことを示します。 It is false.各 $y$ について、ステートメント $\forall x, \; x < y$ は失敗し、反例 $x = y$ が表示されます。
:::

2 つのステートメントには同じ量化子と同じ述語があります。順序が異なるだけで、一方は true、もう一方は false になります。項目 1 では、証人 $y = x + 1$ は $x$ に依存します。各 $x$ は独自の $y$ を取得します。項目 2 では、1 つの $y$ がすべての $x$ に同時にサービスを提供する必要があります。それが管理者と清掃員の違いです。

## グリッド上の絵

小さなドメインでは違いがわかります。 Let both letters run through the numbers 1 to 5, and draw a dot at the point $(x, y)$ of a grid when $P(x, y)$ is true.次に、$\forall x \, \exists y \, P(x, y)$ は、各列に少なくとも 1 つのドットがあることを示します。ステートメント $\exists y \, \forall x \, P(x, y)$ は、一部の行がドットでいっぱいであることを示しています。 @fig:quant-quantifier-grid は 2 つのパターンを示します。

::: figure fig:quant-quantifier-grid {fig=f1-quantifier-grid width=0.9}
1 から 5 までの数値のペアに関する 2 つの述語。述語が true の場合はドットが付きます。 (a) $x + y = 6$ の場合、各列に 1 つのドットがあるため、$\forall x \, \exists y$ は成立しますが、どの行も埋まっていないため、$\exists y \, \forall x$ は失敗します。 (b) $x \le y$ の場合、一番上の行がいっぱいなので、$y = 5$ を証人として $\exists y \, \forall x$ が成立し、各列にもドットが付きます。
:::

行全体には各列にドットが表示されます。したがって、「いっぱいの行がある」ということは、「各列にドットがある」ことを意味します。これはグリッド上だけでなく、各述語にも当てはまります。

::: proposition prop:exists-forall-implies-forall-exists ($\exists\forall$ は $\forall\exists$ を意味します)
$P(x, y)$ を 2 文字の述語とします。 $\exists y \, \forall x \, P(x, y)$ が true の場合、$\forall x \, \exists y \, P(x, y)$ も true になります。
:::

::: proof
$\exists y \, \forall x \, P(x, y)$ が true であると仮定します。 Then there is an object $b$ such that $P(x, b)$ is true for each $x$. Now let $a$ be an arbitrary object of the domain of $x$. Then $P(a, b)$ is true, so $b$ is a witness for $\exists y \, P(a, y)$. $a$ は任意なので、$\forall x \, \exists y \, P(x, y)$ は true です。
:::

::: lean prop:exists-forall-implies-forall-exists
:::

The converse is false. The predicate $x + y = 6$ of @fig:quant-quantifier-grid is a counterexample, and so is $x < y$ on $\mathbb{Z}$ in @ex:quant-order-integers. A hotel can have a card for each door and no master card.

::: remark rem:quant-same-kind (同じ種類の 2 つの量指定子)
Two quantifiers of the same kind can change places. The statements $\forall x \, \forall y \, P(x, y)$ and $\forall y \, \forall x \, P(x, y)$ both say that $P(a, b)$ is true for all pairs, so they have the same truth value.同様に、$\exists x \, \exists y \, P(x, y)$ と $\exists y \, \exists x \, P(x, y)$ は両方とも、少なくとも 1 つのペアについて $P(a, b)$ が真であると述べています。 Only a $\forall$ and an $\exists$ side by side must keep their order. We write $\forall x, y$ for $\forall x \, \forall y$, and $\exists x, y$ for $\exists x \, \exists y$.
:::

## Statements as games

3 つ以上の量化子を使用して、ネストされたステートメントの真偽を判断する方法があります。 Think of the statement as a game of two players.証明者はその命題が真実であることを示したいと考えており、疑念者はそれが偽であることを示したいと考えています。 They read the quantifiers from left to right. $\exists$ ごとに、証明者は文字の値を選択します。 At each $\forall$ the Doubter chooses a value.各プレイヤーには以前の選択肢が表示されます。最終的に述語はステートメントとなり、それが真である場合、証明者が勝ちます。このステートメントはまさに、証明者が疑い者の各プレイに勝つ方法を持っている場合に当てはまります。

::: example ex:quant-game-integers (整数をめぐるゲーム)
$\forall x \in \mathbb{Z}, \; \exists y \in \mathbb{Z}, \; x + y = 0$ を取得してください。疑う人が最初に動き、$x$、たとえば $x = 17$ を選択します。次に、証明者は $y = -17$ を選択し、$17 + (-17) = 0$ が真になります。証明者には、必ず勝つというルールがあります。それは、$y = -x$ と答えることです。 So the statement is true.

Now swap the order: $\exists y \in \mathbb{Z}, \; \forall x \in \mathbb{Z}, \; x + y = 0$.証明者が最初に移動し、$y$、たとえば $y = 5$ を選択します。疑う人はそれを見て、$x = 0$ を選択しますが、$0 + 5 = 0$ は false です。各 $y$ に対して、疑問者は $x = 1 - y$ という答えを持ち、$x + y = 1$ が得られます。したがって、この声明は誤りです。
:::

動きの順序は数量詞の順序です。後で移動したプレイヤーはより多くのものが見えるため、有利になります。 $\forall x \, \exists y$ では、証明者は $y$ を選択する前に $x$ を確認します。 $\exists y \, \forall x$ では、証明者は $y$ ブラインドを選択する必要があります。これが@prop:exists-forall-implies-forall-existsの背後にある理由です。 @fig:quant-quantifier-gameは2試合引き分け。

::: figure fig:quant-quantifier-game {fig=f1-quantifier-game width=1}
ゲームとしての $\mathbb{Z}$ に対するステートメント $\forall x \, \exists y, \; x + y = 0$ および $\exists y \, \forall x, \; x + y = 0$。疑い者は $\forall$ で選択し、証明者は $\exists$ で選択します。 (a) 証明者は $x$ を見て $-x$ と答え、勝ちます。 (b) 証明者は最初に $y$ を選択し、疑者は合計が 1 になる $x$ で答える必要があります。
:::

ゲームでは否定も与えられます。発言の否定は、プレイヤーの役割を交換した同じゲームです。これは @sec:negating-quantifiers のスワップ ルールです。各 $\forall$ は $\exists$ になり、各 $\exists$ は $\forall$ になります。

## 制限のプレビュー

これは、この本の中で 3 つの数量詞を使用した最も重要なステートメントです。 $n = 1, 2, 3, \dots$、つまり $1, \tfrac12, \tfrac13, \tfrac14, \dots$ の数字 $a_n = \tfrac1n$ を見てください。それらはどんどん 0 に近づきます。これを正確に言うと、許容誤差 $\varepsilon > 0$ ごとに、あるインデックス $N$ から、各 $a_n$ が 0 の $\varepsilon$ 以内にあると言います。
$$ \forall \varepsilon > 0, \; \exists N \in \mathbb{N}, \; \forall n \ge N, \; |a_n - 0| < \varepsilon . $$
これは、N1 が与える「$a_n$ が 0 になりやすい」の定義を完全に示したものです。ゲームとしては 3 つの動きがあります。疑う人は、好きなだけ小さいエラー $\varepsilon > 0$ を選択します。証明者はインデックス $N$ を選択します。次に、疑い者はいずれかの $n \ge N$ を選択し、証明者は $|a_n| < \varepsilon$ のときに勝ちます。

::: example ex:quant-limit-game (証明者は $1/n$ で勝ちます)
疑う人に $\varepsilon = \tfrac{1}{100}$ を選択させます。証明者は $N = 101$ を選択します。 $n \ge 101$ ごとに $\tfrac1n \le \tfrac{1}{101} < \tfrac{1}{100}$ が得られるため、証明者が勝ちます。任意の $\varepsilon > 0$ に対して、証明者は自然数 $N > \tfrac1\varepsilon$ を選択します。次に、$n \ge N$ ごとに $n > \tfrac1\varepsilon$ が得られるため、$\tfrac1n < \varepsilon$ になります。 Prover には各プレイに勝つルールがあるため、この記述は真実です。
:::

ゲームでは、インデックス $N$ は $\varepsilon$ に依存します。エラーが小さい場合は、後のインデックスが要求されます。 @fig:quant-limit-preview は、0 付近の幅 $\varepsilon$ のバンドと、その後すべてのポイントがバンド内に留まるインデックス $N$ を示します。

::: figure fig:quant-limit-preview {fig=f1-limit-preview width=0.9}
$n = 1, 2, \dots, 20$ に対するポイントとしての数値 $a_n = 1/n$。影付きのバンドは、$\varepsilon = 0.15$ 内の 0 の数値を保持します。インデックス $N = 7$ 以降、各ポイントはバンド内にあります。小さい $\varepsilon$ には大きい $N$ が必要です。
:::

ここで、スワップ ルールは、数値 $b_n$ が 0 になる傾向がないことが何を意味するかを示します。
$$ \exists \varepsilon > 0, \; \forall N \in \mathbb{N}, \; \exists n \ge N, \; |b_n| \ge \varepsilon . $$
There is an error $\varepsilon$ such that, however late you start, some later term is at least $\varepsilon$ away from 0. For $b_n = (-1)^n$ the error $\varepsilon = \tfrac12$ works: each term has $|b_n| = 1 \ge \tfrac12$.

::: pitfall pit:quant-order-limit (定義内の順序を入れ替える)
Swap the first two quantifiers in the definition of a limit, and you get $\exists N, \; \forall \varepsilon > 0, \; \forall n \ge N, \; |a_n| < \varepsilon$. This says that one index $N$ works for all errors at once, so that $|a_n| < \varepsilon$ for each $\varepsilon > 0$, and so $a_n = 0$ for all $n \ge N$.番号 $\tfrac1n$ にはこの特性がありません。 Never change the order of a $\forall$ and an $\exists$ in a definition.
:::

::: check chk:quant-nested
1. Give the truth value of each statement over $\mathbb{N}$. (a) $\exists x \, \forall y, \; x \le y$。 (b) $\forall y \, \exists x, \; x < y$。 (c) $\forall x \, \exists y, \; y = x^2$。 (d) $\exists y \, \forall x, \; y = x^2$。
2. In the limit game for $a_n = \tfrac1n$, the Doubter chooses $\varepsilon = 0.003$.証明者が勝つインデックス $N$ を与えてください。
3. $\forall x \in \mathbb{R}, \; \exists y \in \mathbb{R}, \; y^2 = x$ を否定します。 Which one is true, the statement or its negation?
:::
