---
title: 概要
---

- おそらく、$\mathsf{Set}$ の冪集合モナドとアクションモナドのリストにはそれぞれ、単位則と結合則 (@sec:mnd-examples、@def:mnd-monad) を満たす単位 $\eta$ と乗算 $\mu$ があります。コモナドは双対です。
- ポセット上のモナドは閉包演算子であるため、空間のクラトフスキー閉包はモナド (@prop:mnd-closure-operator) です。各付加物 $F \dashv G$ はモナド $G F$ とコモナド $F G$ (@thm:mnd-from-adjunction) を与えます。
- $T$ の代数は、$a \circ \eta = 1$ および $a \circ \mu = a \circ T(a)$ (@def:mnd-algebra) を含むマップ $a \colon T(X) \to X$ です。リスト代数はモノイド (@thm:mnd-list-monoids)、べき集合代数は完全格子 (@prop:mnd-power-set-algebras) です。
- Kleisli 圏には射 $X \to T(Y)$ (@def:mnd-kleisli) があります。たぶんモナドの場合、それは部分関数 (@prop:mnd-maybe-partial) のカテゴリであり、冪集合 モナドの場合、それは関係のカテゴリです。
- すべてのモナドは、Eilenberg-Moore の付加および Kleisli の付加 (@thm:mnd-eilenberg-moore) に由来します。モナド $T$ との付加のうち、比較関手 (@thm:mnd-initial-terminal) によると、Kleisli のものは初期であり、Eilenberg-Moore のものは末端です。
- スプリット・コイコライザーは、すべての関手 (@def:mnd-split-coequalizer) によって保存されます。ベックの定理: 右随伴物は、分割等化器 (@thm:mnd-beck) に送信するペアの等化器を作成するとき、まさにモナドです。グループ、可換リング、モジュールは $\mathsf{Set}$ (@prop:mnd-grp-monadic) 上でモナディックですが、スペースはモナディックではありません (@prop:mnd-top-not-monadic)。
- 限外フィルターは、有限 $X$ に対して $\beta X = X$ を使用して、$\mathsf{Set}$ 上にモナド $\beta$ を形成します。その代数はコンパクト ハウスドルフ空間 (@thm:mnd-manes) です。
- エフェクトのあるプログラムはクライスリ射、バインドはクライスリ合成(@sec:mnd-programs)です。状態モナドは指数付加から来ています。

## 記号

|記号 |意味 |セクション |
| --- | --- | --- |
| $\mathcal{C}_T$ |圏 $\mathcal{C}$ 上のモナド $T$ の Kleisli 圏 | |
| $\mathcal{C}^T$ |カテゴリ $\mathcal{C}$ 上のモナド $T$ の代数のアイレンバーグ・ムーア圏 | |
