---
title: 概要
---

- 命令 $<_{\mathbf{L}}$ は、ステージごとにセットを比較し、次に最初の式で比較し、次に最初のパラメータ (@def:gchl-order) で比較します。 $\mathbf{L}$ の順序が良く、絶対的 (@prop:gchl-order-absolute) です。
- $\mathbf{V} = \mathbf{L}$ では、パラメーターのない 1 つの式が宇宙を適切に順序付けるため、選択した公理は真になります (@thm:gchl-choice)。
- $L_\delta$ で $\sigma$ が true である基本サブモデル $X \preccurlyeq L_\delta$ の崩壊は、ステージ $L_\beta$ です。 $X$ (@thm:gchl-condensation) の推移的なサブセットの要素は移動しません。
- $\mathbf{V} = \mathbf{L}$ の下では、無限基数 $\kappa$ の各サブセットは $L_{\kappa^+}$ (@lem:gchl-subsets) にあります。つまり、$2^\kappa = \kappa^+$（@thm:gchl-gch）です。
- ZF が一貫している場合、GCH および $\mathbf{V} = \mathbf{L}$ を含む ZFC は一貫しています (@thm:gchl-consistency)。
- 弱くアクセス不可能な基数は、$\mathbf{L}$ (@prop:gchl-inaccessible) ではアクセスできません。
- $\Diamond$ は、1 つの推測シーケンスが定常セット (@def:gchl-diamond) 上の $\omega_1$ の各サブセットをキャッチすることを示します。これは $\mathbf{V} = \mathbf{L}$ (@thm:gchl-diamond) では true であり、CH (@prop:gchl-diamond-ch) を意味します。
- ZFC は、Aronszajn ツリー (@thm:gchl-aronszajn) が存在することを証明します。 Suslin ツリーが存在し (@thm:gchl-suslin-line)、$\Diamond$ が 1 つを与える (@thm:gchl-suslin-tree) 場合、Suslin ラインは正確に存在します。
- $\mathbf{V} = \mathbf{L}[A]$ と $A \subseteq \omega_1$ の場合、GCH は true (@thm:gchl-l-of-a) になります。

## 記号

|記号 |意味 |セクション |
| --- | --- | --- |
| $<_{\mathbf{L}}$ | $\mathbf{L}$ の標準的な順序 | |
| $\#x$ | $x \in V_\omega$ のアッカーマン数 | |
| $\vartheta$ | $<_{\mathbf{L}}$ を定義する式 | |
| $\pi$ |サブモデル $X$ の崩壊 | |
| $\Diamond$ |ダイヤモンドの原理 | @sec:gchl-diamond |
| $T_\alpha$ |ツリーのレベル $\alpha$ $T$ | |
| $T \restriction \alpha$ | $T$ のレベル $\alpha$ より下の部分 | |
| $K_x$ | $x$ | を介したブランチのセット|
| $\omega_1^{\mathbf{L}[a]}$ | $\mathbf{L}[a]$ の最初の不可算順序数 | |
